import sqlite3

import pytest
from fastapi.testclient import TestClient

import app as app_module
import db


@pytest.fixture()
def client(tmp_path):
    db.DB_PATH = tmp_path / "tickets.db"
    db.init_db()
    db.create_user("admin", "adminpw", "admin")
    db.create_user("ops", "opspw", "ops")
    db.create_user("req", "reqpw", "requester")
    db.create_user("req2", "req2pw", "requester")
    with TestClient(app_module.app) as c:
        yield c


def login(client, username, password):
    return client.post("/login", data={"username": username, "password": password})


def make_resource(name="srv1", status="空闲", owner="张三"):
    return db.create_resource({
        "name": name,
        "type": "物理服务器",
        "status": status,
        "owner": owner,
        "department": "基础设施",
        "spec": "2C4G",
    }, "admin")


def submit_ticket(client, resource_type="云主机", purpose="跑测试"):
    return client.post("/tickets", data={
        "resource_type": resource_type,
        "spec": "2C4G",
        "quantity": "1",
        "department": "业务",
        "purpose": purpose,
        "due_date": "2026-12-31",
    })


def only_ticket_id():
    return db.list_tickets()[0]["id"]


def test_requester_cannot_modify_resources(client):
    login(client, "req", "reqpw")
    assert client.get("/resources").status_code == 200
    assert client.get("/resources/new").status_code == 403
    assert client.post("/resources", data={"name": "x"}).status_code == 403


def test_application_submit_and_validation(client):
    login(client, "req", "reqpw")
    response = submit_ticket(client)
    assert response.status_code == 200
    assert "待审批" in response.text
    ticket = db.list_tickets()[0]
    assert ticket["requester"] == "req"
    assert ticket["status"] == "待审批"

    response = client.post("/tickets", data={"resource_type": "云主机"})
    assert response.status_code == 400
    assert "缺少用途" in response.text
    assert len(db.list_tickets()) == 1


def test_requester_only_sees_own_tickets(client):
    login(client, "req", "reqpw")
    submit_ticket(client, resource_type="云主机")
    login(client, "req2", "req2pw")
    submit_ticket(client, resource_type="数据库")
    login(client, "req", "reqpw")
    response = client.get("/tickets")
    assert "云主机" in response.text
    assert "数据库" not in response.text


def test_non_admin_cannot_approve(client):
    login(client, "req", "reqpw")
    submit_ticket(client)
    ticket_id = only_ticket_id()
    login(client, "ops", "opspw")
    assert client.post(f"/tickets/{ticket_id}/approve").status_code == 403


def test_approve_start_fulfill_flow(client):
    resource_id = make_resource("idle-1", status="空闲")

    login(client, "req", "reqpw")
    submit_ticket(client)
    ticket_id = only_ticket_id()

    login(client, "admin", "adminpw")
    assert client.post(f"/tickets/{ticket_id}/approve").status_code == 200
    assert db.get_ticket(ticket_id)["status"] == "待处理"

    login(client, "ops", "opspw")
    assert client.post(f"/tickets/{ticket_id}/start").status_code == 200
    assert db.get_ticket(ticket_id)["status"] == "处理中"

    assert client.post(
        f"/tickets/{ticket_id}/fulfill", data={"resource_id": str(resource_id)}
    ).status_code == 200
    ticket = db.get_ticket(ticket_id)
    assert ticket["status"] == "已完成"
    assert ticket["resource_id"] == resource_id
    assert db.get_resource(resource_id)["status"] == "在用"

    actions = [log["action"] for log in db.list_ticket_logs(ticket_id)]
    for action in ("create", "approve", "start", "fulfill"):
        assert action in actions


def test_fulfill_rejects_non_idle_resource(client):
    resource_id = make_resource("busy-1", status="在用")

    login(client, "req", "reqpw")
    submit_ticket(client)
    ticket_id = only_ticket_id()
    login(client, "admin", "adminpw")
    client.post(f"/tickets/{ticket_id}/approve")
    login(client, "ops", "opspw")
    client.post(f"/tickets/{ticket_id}/start")

    response = client.post(
        f"/tickets/{ticket_id}/fulfill", data={"resource_id": str(resource_id)}
    )
    assert response.status_code == 200
    assert "只能分配空闲资源" in response.text
    assert db.get_ticket(ticket_id)["status"] == "处理中"
    assert db.get_resource(resource_id)["status"] == "在用"


def test_fulfill_rejects_invalid_resource_id(client):
    login(client, "req", "reqpw")
    submit_ticket(client)
    ticket_id = only_ticket_id()
    login(client, "admin", "adminpw")
    client.post(f"/tickets/{ticket_id}/approve")
    login(client, "ops", "opspw")
    client.post(f"/tickets/{ticket_id}/start")
    response = client.post(
        f"/tickets/{ticket_id}/fulfill", data={"resource_id": "abc"}
    )
    assert response.status_code == 200
    assert "资源编号无效" in response.text
    assert db.get_ticket(ticket_id)["status"] == "处理中"


def test_release_ticket_flow(client):
    resource_id = make_resource("used-1", status="在用")

    login(client, "req", "reqpw")
    response = client.post(f"/resources/{resource_id}/release")
    assert response.status_code == 200
    ticket_id = only_ticket_id()
    assert db.get_ticket(ticket_id)["type"] == "回收"
    assert db.get_ticket(ticket_id)["status"] == "待处理"

    login(client, "ops", "opspw")
    client.post(f"/tickets/{ticket_id}/start")
    client.post(f"/tickets/{ticket_id}/fulfill")
    assert db.get_ticket(ticket_id)["status"] == "已完成"
    assert db.get_resource(resource_id)["status"] == "空闲"


def test_release_rejects_idle_resource(client):
    resource_id = make_resource("idle-2", status="空闲")
    login(client, "req", "reqpw")
    response = client.post(f"/resources/{resource_id}/release")
    assert response.status_code == 200
    assert "只有在用资源可回收" in response.text
    assert db.list_tickets() == []


def test_requester_cannot_cancel_others(client):
    login(client, "req", "reqpw")
    submit_ticket(client)
    ticket_id = only_ticket_id()
    login(client, "req2", "req2pw")
    assert client.post(f"/tickets/{ticket_id}/cancel").status_code == 403


def test_requester_can_cancel_own(client):
    login(client, "req", "reqpw")
    submit_ticket(client)
    ticket_id = only_ticket_id()
    assert client.post(f"/tickets/{ticket_id}/cancel").status_code == 200
    assert db.get_ticket(ticket_id)["status"] == "已取消"
    assert "cancel" in [log["action"] for log in db.list_ticket_logs(ticket_id)]


def test_user_role_migration(tmp_path):
    path = tmp_path / "old.db"
    conn = sqlite3.connect(path)
    conn.execute(
        "CREATE TABLE user (id INTEGER PRIMARY KEY AUTOINCREMENT,"
        " username TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL,"
        " role TEXT NOT NULL CHECK (role IN ('admin', 'ops')))"
    )
    conn.execute("INSERT INTO user (username, password_hash, role) VALUES ('a', 'x', 'admin')")
    conn.commit()
    conn.close()

    db.DB_PATH = path
    db.init_db()
    db.create_user("r", "secret", "requester")
    assert db.get_user("r")["role"] == "requester"
    assert db.get_user("a")["role"] == "admin"
