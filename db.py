from __future__ import annotations

import hashlib
import hmac
import json
import os
import secrets
import sqlite3
from contextlib import contextmanager
from datetime import datetime, timezone
from pathlib import Path

DB_PATH = Path(os.environ.get("OMNIX_DB", "omnix.db"))

TYPES = ["物理服务器", "云主机", "数据库", "其他"]
STATUSES = ["空闲", "在用", "维护中", "已回收"]
ROLES = ["admin", "ops", "requester"]
TICKET_TYPES = ["申请", "回收"]
TICKET_STATUSES = ["待审批", "已驳回", "待处理", "处理中", "已完成", "已取消"]
REQUIRED = ["name", "type", "status", "owner", "department"]
COLUMNS = [
    "name", "type", "provider", "external_id", "spec", "ip", "private_ip",
    "region", "status", "owner", "department", "business_system",
    "cost_center", "tags", "notes",
]

SCHEMA = """
CREATE TABLE IF NOT EXISTS user (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role TEXT NOT NULL CHECK (role IN ('admin', 'ops', 'requester'))
);
CREATE TABLE IF NOT EXISTS resource (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE,
  type TEXT NOT NULL,
  provider TEXT NOT NULL DEFAULT '',
  external_id TEXT NOT NULL DEFAULT '',
  spec TEXT NOT NULL DEFAULT '',
  ip TEXT NOT NULL DEFAULT '',
  private_ip TEXT NOT NULL DEFAULT '',
  region TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  owner TEXT NOT NULL,
  department TEXT NOT NULL,
  business_system TEXT NOT NULL DEFAULT '',
  cost_center TEXT NOT NULL DEFAULT '',
  tags TEXT NOT NULL DEFAULT '[]',
  notes TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS resource_log (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  resource_id INTEGER NOT NULL,
  actor TEXT NOT NULL,
  action TEXT NOT NULL,
  changes TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS ticket (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  type TEXT NOT NULL CHECK (type IN ('申请', '回收')),
  title TEXT NOT NULL,
  requester TEXT NOT NULL,
  department TEXT NOT NULL DEFAULT '',
  resource_type TEXT NOT NULL DEFAULT '',
  spec TEXT NOT NULL DEFAULT '',
  quantity INTEGER NOT NULL DEFAULT 1,
  purpose TEXT NOT NULL DEFAULT '',
  due_date TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  reject_reason TEXT NOT NULL DEFAULT '',
  assignee TEXT NOT NULL DEFAULT '',
  resource_id INTEGER,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS ticket_log (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ticket_id INTEGER NOT NULL,
  actor TEXT NOT NULL,
  action TEXT NOT NULL,
  changes TEXT NOT NULL,
  created_at TEXT NOT NULL
);
"""


class ValidationError(ValueError):
    def __init__(self, errors):
        self.errors = errors
        super().__init__(str(errors))


def now() -> str:
    return datetime.now(timezone.utc).isoformat(timespec="seconds")


@contextmanager
def connect():
    conn = sqlite3.connect(DB_PATH)
    conn.row_factory = sqlite3.Row
    try:
        yield conn
        conn.commit()
    finally:
        conn.close()


def init_db() -> None:
    with connect() as c:
        c.executescript(SCHEMA)
        _migrate_user_role(c)


def _migrate_user_role(c) -> None:
    """旧库的 user 表把角色限制为 admin/ops，需重建以支持 requester。"""
    row = c.execute(
        "SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'user'"
    ).fetchone()
    if row is None or "requester" in row["sql"]:
        return
    c.executescript("""
    ALTER TABLE user RENAME TO user_old;
    CREATE TABLE user (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      username TEXT NOT NULL UNIQUE,
      password_hash TEXT NOT NULL,
      role TEXT NOT NULL CHECK (role IN ('admin', 'ops', 'requester'))
    );
    INSERT INTO user (id, username, password_hash, role)
      SELECT id, username, password_hash, role FROM user_old;
    DROP TABLE user_old;
    """)


# ---- 认证 ----

def hash_password(password: str) -> str:
    salt = secrets.token_hex(16)
    digest = hashlib.pbkdf2_hmac("sha256", password.encode(), bytes.fromhex(salt), 100_000)
    return f"pbkdf2_sha256$100000${salt}${digest.hex()}"


def verify_password(password: str, stored: str) -> bool:
    try:
        _, iterations, salt, digest = stored.split("$")
        actual = hashlib.pbkdf2_hmac(
            "sha256", password.encode(), bytes.fromhex(salt), int(iterations)
        )
        return hmac.compare_digest(actual.hex(), digest)
    except (ValueError, TypeError):
        return False


def create_user(username: str, password: str, role: str = "ops") -> None:
    if role not in ROLES:
        raise ValueError(f"未知角色: {role}")
    with connect() as c:
        c.execute(
            "INSERT INTO user (username, password_hash, role) VALUES (?, ?, ?)",
            (username, hash_password(password), role),
        )


def get_user(username: str):
    with connect() as c:
        row = c.execute("SELECT * FROM user WHERE username = ?", (username,)).fetchone()
    return dict(row) if row else None


def list_users():
    with connect() as c:
        rows = c.execute("SELECT id, username, role FROM user ORDER BY id").fetchall()
    return [dict(r) for r in rows]


def init_admin(username: str, password: str) -> str:
    with connect() as c:
        existing = c.execute("SELECT id FROM user WHERE username = ?", (username,)).fetchone()
        if existing:
            c.execute(
                "UPDATE user SET password_hash = ?, role = 'admin' WHERE id = ?",
                (hash_password(password), existing["id"]),
            )
            return "updated"
        c.execute(
            "INSERT INTO user (username, password_hash, role) VALUES (?, ?, 'admin')",
            (username, hash_password(password)),
        )
        return "created"


# ---- 资源 ----

def clean(data: dict) -> dict:
    out = {}
    for col in COLUMNS:
        value = data.get(col, "")
        if isinstance(value, str):
            value = value.strip()
        out[col] = value or ""
    tags = out["tags"]
    if tags and not tags.startswith("["):
        parts = [t.strip() for t in tags.split(";") if t.strip()]
        out["tags"] = json.dumps(parts, ensure_ascii=False)
    elif not tags:
        out["tags"] = "[]"
    return out


def validate(data: dict) -> list[str]:
    errors = []
    for field in REQUIRED:
        if not data.get(field):
            errors.append(f"缺少必填字段: {field}")
    if data.get("type") and data["type"] not in TYPES:
        errors.append(f"类型无效: {data['type']}")
    if data.get("status") and data["status"] not in STATUSES:
        errors.append(f"状态无效: {data['status']}")
    return errors


def tags_list(raw) -> list[str]:
    try:
        value = json.loads(raw or "[]")
        return value if isinstance(value, list) else [str(value)]
    except (ValueError, TypeError):
        return [t for t in str(raw or "").split(";") if t]


def _add_log(c, resource_id: int, actor: str, action: str, changes: dict) -> None:
    c.execute(
        "INSERT INTO resource_log (resource_id, actor, action, changes, created_at)"
        " VALUES (?, ?, ?, ?, ?)",
        (resource_id, actor or "system", action,
         json.dumps(changes, ensure_ascii=False), now()),
    )


def _insert(c, data: dict, actor: str) -> int:
    cols = COLUMNS + ["created_at", "updated_at"]
    timestamp = now()
    values = [data[k] for k in COLUMNS] + [timestamp, timestamp]
    placeholders = ",".join("?" for _ in cols)
    try:
        c.execute(
            f"INSERT INTO resource ({','.join(cols)}) VALUES ({placeholders})", values
        )
    except sqlite3.IntegrityError:
        raise ValidationError([f"名称已存在: {data['name']}"])
    resource_id = c.execute("SELECT last_insert_rowid() AS id").fetchone()["id"]
    _add_log(c, resource_id, actor, "create", {k: data[k] for k in COLUMNS if data[k]})
    return resource_id


def create_resource(data: dict, actor: str) -> int:
    data = clean(data)
    errors = validate(data)
    if errors:
        raise ValidationError(errors)
    with connect() as c:
        return _insert(c, data, actor)


def update_resource(resource_id: int, data: dict, actor: str):
    data = clean(data)
    errors = validate(data)
    if errors:
        raise ValidationError(errors)
    with connect() as c:
        old = c.execute("SELECT * FROM resource WHERE id = ?", (resource_id,)).fetchone()
        if not old:
            return None
        changes = {
            k: {"from": old[k], "to": data[k]}
            for k in COLUMNS if (old[k] or "") != data[k]
        }
        assignments = ",".join(f"{k} = ?" for k in COLUMNS)
        try:
            c.execute(
                f"UPDATE resource SET {assignments}, updated_at = ? WHERE id = ?",
                [data[k] for k in COLUMNS] + [now(), resource_id],
            )
        except sqlite3.IntegrityError:
            raise ValidationError([f"名称已存在: {data['name']}"])
        if changes:
            _add_log(c, resource_id, actor, "update", changes)
    return changes


def delete_resource(resource_id: int, actor: str) -> bool:
    with connect() as c:
        old = c.execute("SELECT * FROM resource WHERE id = ?", (resource_id,)).fetchone()
        if not old:
            return False
        _add_log(c, resource_id, actor, "delete", {k: old[k] for k in COLUMNS if old[k]})
        c.execute("DELETE FROM resource WHERE id = ?", (resource_id,))
    return True


def get_resource(resource_id: int):
    with connect() as c:
        row = c.execute("SELECT * FROM resource WHERE id = ?", (resource_id,)).fetchone()
    return dict(row) if row else None


def list_resources(q: str = "", rtype: str = "", status: str = "", department: str = ""):
    sql = "SELECT * FROM resource WHERE 1 = 1"
    params: list[str] = []
    if q:
        like = f"%{q}%"
        sql += (" AND (name LIKE ? OR ip LIKE ? OR private_ip LIKE ?"
                " OR owner LIKE ? OR tags LIKE ?)")
        params += [like] * 5
    if rtype:
        sql += " AND type = ?"
        params.append(rtype)
    if status:
        sql += " AND status = ?"
        params.append(status)
    if department:
        sql += " AND department = ?"
        params.append(department)
    sql += " ORDER BY updated_at DESC, id DESC"
    with connect() as c:
        rows = c.execute(sql, params).fetchall()
    return [dict(r) for r in rows]


def list_departments() -> list[str]:
    with connect() as c:
        rows = c.execute(
            "SELECT DISTINCT department FROM resource WHERE department <> ''"
            " ORDER BY department"
        ).fetchall()
    return [r["department"] for r in rows]


def list_logs(resource_id: int):
    with connect() as c:
        rows = c.execute(
            "SELECT * FROM resource_log WHERE resource_id = ? ORDER BY id DESC",
            (resource_id,),
        ).fetchall()
    logs = []
    for r in rows:
        item = dict(r)
        item["changes"] = json.loads(item["changes"])
        logs.append(item)
    return logs


def import_csv(rows, actor: str) -> int:
    with connect() as c:
        existing = {r["name"] for r in c.execute("SELECT name FROM resource")}
    prepared, errors, seen = [], [], set()
    for line, raw in enumerate(rows, start=2):
        data = clean({k: raw.get(k, "") for k in COLUMNS})
        row_errors = validate(data)
        if data["name"] in existing:
            row_errors.append(f"名称已存在: {data['name']}")
        if data["name"] in seen:
            row_errors.append(f"文件内名称重复: {data['name']}")
        if row_errors:
            errors.append({"line": line, "name": data["name"], "errors": row_errors})
        seen.add(data["name"])
        prepared.append(data)
    if errors:
        raise ValidationError(errors)
    with connect() as c:
        for data in prepared:
            _insert(c, data, actor)
    return len(prepared)


# ---- 工单 ----

_TRANSITIONS = {
    "申请": {
        "待审批": ("待处理", "已驳回", "已取消"),
        "待处理": ("处理中", "已取消"),
        "处理中": ("已完成",),
    },
    "回收": {
        "待处理": ("处理中", "已取消"),
        "处理中": ("已完成",),
    },
}


def _add_ticket_log(c, ticket_id: int, actor: str, action: str, changes: dict) -> None:
    c.execute(
        "INSERT INTO ticket_log (ticket_id, actor, action, changes, created_at)"
        " VALUES (?, ?, ?, ?, ?)",
        (ticket_id, actor or "system", action,
         json.dumps(changes, ensure_ascii=False), now()),
    )


def _check_transition(ticket, target: str) -> None:
    allowed = _TRANSITIONS.get(ticket["type"], {}).get(ticket["status"], ())
    if target not in allowed:
        raise ValidationError(
            [f"工单当前状态为「{ticket['status']}」，不能变更为「{target}」"]
        )


def _fetch_ticket(c, ticket_id: int):
    return c.execute("SELECT * FROM ticket WHERE id = ?", (ticket_id,)).fetchone()


def get_ticket(ticket_id: int):
    with connect() as c:
        row = _fetch_ticket(c, ticket_id)
    return dict(row) if row else None


def list_tickets(requester: str | None = None, status: str = "", ttype: str = ""):
    sql = "SELECT * FROM ticket WHERE 1 = 1"
    params: list = []
    if requester is not None:
        sql += " AND requester = ?"
        params.append(requester)
    if status:
        sql += " AND status = ?"
        params.append(status)
    if ttype:
        sql += " AND type = ?"
        params.append(ttype)
    sql += " ORDER BY id DESC"
    with connect() as c:
        rows = c.execute(sql, params).fetchall()
    return [dict(r) for r in rows]


def list_ticket_logs(ticket_id: int):
    with connect() as c:
        rows = c.execute(
            "SELECT * FROM ticket_log WHERE ticket_id = ? ORDER BY id DESC",
            (ticket_id,),
        ).fetchall()
    logs = []
    for r in rows:
        item = dict(r)
        item["changes"] = json.loads(item["changes"])
        logs.append(item)
    return logs


def create_application(data: dict, requester: str) -> int:
    resource_type = str(data.get("resource_type", "")).strip()
    purpose = str(data.get("purpose", "")).strip()
    errors = []
    if not resource_type:
        errors.append("缺少资源类型")
    if not purpose:
        errors.append("缺少用途")
    try:
        quantity = int(data.get("quantity") or 1)
    except (TypeError, ValueError):
        raise ValidationError(["数量必须是整数"])
    if quantity < 1:
        errors.append("数量至少为 1")
    if errors:
        raise ValidationError(errors)
    spec = str(data.get("spec", "")).strip()
    title = f"{resource_type} {spec} x{quantity}".strip()
    timestamp = now()
    with connect() as c:
        c.execute(
            "INSERT INTO ticket (type, title, requester, department, resource_type,"
            " spec, quantity, purpose, due_date, status, created_at, updated_at)"
            " VALUES ('申请', ?, ?, ?, ?, ?, ?, ?, ?, '待审批', ?, ?)",
            (title, requester, str(data.get("department", "")).strip(),
             resource_type, spec, quantity, purpose,
             str(data.get("due_date", "")).strip(), timestamp, timestamp),
        )
        ticket_id = c.execute("SELECT last_insert_rowid() AS id").fetchone()["id"]
        _add_ticket_log(c, ticket_id, requester, "create",
                        {"type": "申请", "title": title, "purpose": purpose})
    return ticket_id


def create_release(resource_id: int, requester: str) -> int:
    with connect() as c:
        resource = c.execute("SELECT * FROM resource WHERE id = ?", (resource_id,)).fetchone()
        if not resource:
            raise ValidationError(["资源不存在"])
        if resource["status"] != "在用":
            raise ValidationError(["只有在用资源可回收"])
        pending = c.execute(
            "SELECT id FROM ticket WHERE type = '回收' AND resource_id = ?"
            " AND status IN ('待处理', '处理中')",
            (resource_id,),
        ).fetchone()
        if pending:
            raise ValidationError(["该资源已有未完成的回收工单"])
        timestamp = now()
        title = f"回收 {resource['name']}"
        c.execute(
            "INSERT INTO ticket (type, title, requester, department, resource_type,"
            " resource_id, status, created_at, updated_at)"
            " VALUES ('回收', ?, ?, ?, ?, ?, '待处理', ?, ?)",
            (title, requester, resource["department"], resource["type"],
             resource_id, timestamp, timestamp),
        )
        ticket_id = c.execute("SELECT last_insert_rowid() AS id").fetchone()["id"]
        _add_ticket_log(c, ticket_id, requester, "create",
                        {"type": "回收", "resource": resource["name"]})
    return ticket_id


def approve_ticket(ticket_id: int, actor: str) -> None:
    with connect() as c:
        ticket = _fetch_ticket(c, ticket_id)
        if not ticket:
            raise ValidationError(["工单不存在"])
        _check_transition(ticket, "待处理")
        c.execute(
            "UPDATE ticket SET status = '待处理', updated_at = ? WHERE id = ?",
            (now(), ticket_id),
        )
        _add_ticket_log(c, ticket_id, actor, "approve",
                        {"status": {"from": ticket["status"], "to": "待处理"}})


def reject_ticket(ticket_id: int, actor: str, reason: str) -> None:
    reason = str(reason or "").strip()
    if not reason:
        raise ValidationError(["请填写驳回原因"])
    with connect() as c:
        ticket = _fetch_ticket(c, ticket_id)
        if not ticket:
            raise ValidationError(["工单不存在"])
        _check_transition(ticket, "已驳回")
        c.execute(
            "UPDATE ticket SET status = '已驳回', reject_reason = ?, updated_at = ?"
            " WHERE id = ?",
            (reason, now(), ticket_id),
        )
        _add_ticket_log(c, ticket_id, actor, "reject",
                        {"status": {"from": ticket["status"], "to": "已驳回"},
                         "reason": reason})


def start_ticket(ticket_id: int, actor: str) -> None:
    with connect() as c:
        ticket = _fetch_ticket(c, ticket_id)
        if not ticket:
            raise ValidationError(["工单不存在"])
        _check_transition(ticket, "处理中")
        c.execute(
            "UPDATE ticket SET status = '处理中', assignee = ?, updated_at = ?"
            " WHERE id = ?",
            (actor, now(), ticket_id),
        )
        _add_ticket_log(c, ticket_id, actor, "start",
                        {"status": {"from": ticket["status"], "to": "处理中"},
                         "assignee": actor})


def fulfill_ticket(ticket_id: int, actor: str, resource_id: int | None = None) -> None:
    with connect() as c:
        ticket = _fetch_ticket(c, ticket_id)
        if not ticket:
            raise ValidationError(["工单不存在"])
        _check_transition(ticket, "已完成")
        if ticket["type"] == "申请":
            if not resource_id:
                raise ValidationError(["请选择要分配的资源"])
            resource = c.execute(
                "SELECT * FROM resource WHERE id = ?", (resource_id,)
            ).fetchone()
            if not resource:
                raise ValidationError(["资源不存在"])
            if resource["status"] != "空闲":
                raise ValidationError(["只能分配空闲资源"])
            c.execute(
                "UPDATE resource SET status = '在用', updated_at = ? WHERE id = ?",
                (now(), resource_id),
            )
            c.execute(
                "UPDATE ticket SET status = '已完成', resource_id = ?, updated_at = ?"
                " WHERE id = ?",
                (resource_id, now(), ticket_id),
            )
            changes = {
                "resource": resource["name"],
                "resource_status": {"from": "空闲", "to": "在用"},
            }
        else:
            resource_id = ticket["resource_id"]
            resource = c.execute(
                "SELECT * FROM resource WHERE id = ?", (resource_id,)
            ).fetchone()
            if not resource:
                raise ValidationError(["关联资源不存在"])
            c.execute(
                "UPDATE resource SET status = '空闲', updated_at = ? WHERE id = ?",
                (now(), resource_id),
            )
            c.execute(
                "UPDATE ticket SET status = '已完成', updated_at = ? WHERE id = ?",
                (now(), ticket_id),
            )
            changes = {
                "resource": resource["name"],
                "resource_status": {"from": resource["status"], "to": "空闲"},
            }
        _add_ticket_log(c, ticket_id, actor, "fulfill", changes)


def cancel_ticket(ticket_id: int, actor: str) -> None:
    with connect() as c:
        ticket = _fetch_ticket(c, ticket_id)
        if not ticket:
            raise ValidationError(["工单不存在"])
        _check_transition(ticket, "已取消")
        c.execute(
            "UPDATE ticket SET status = '已取消', updated_at = ? WHERE id = ?",
            (now(), ticket_id),
        )
        _add_ticket_log(c, ticket_id, actor, "cancel",
                        {"status": {"from": ticket["status"], "to": "已取消"}})
