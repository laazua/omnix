from __future__ import annotations

import csv
import io
import os
import sys
from urllib.parse import quote

from fastapi import FastAPI, HTTPException, Request
from fastapi.responses import HTMLResponse, RedirectResponse, StreamingResponse
from fastapi.staticfiles import StaticFiles
from fastapi.templating import Jinja2Templates
from starlette.middleware.sessions import SessionMiddleware

import db

app = FastAPI(title="Omnix 资源台账")
app.mount("/static", StaticFiles(directory="static"), name="static")
templates = Jinja2Templates(directory="templates")


@app.middleware("http")
async def auth_guard(request: Request, call_next):
    path = request.url.path
    if path.startswith("/static") or path in ("/login", "/favicon.ico"):
        return await call_next(request)
    if not request.session.get("username"):
        return RedirectResponse("/login", status_code=303)
    return await call_next(request)


# SessionMiddleware 需在 auth_guard 外层，后添加者更靠外
app.add_middleware(SessionMiddleware, secret_key=os.environ.get("OMNIX_SECRET", "dev-only-secret"))


@app.on_event("startup")
def _startup() -> None:
    db.init_db()


def current_user(request: Request):
    username = request.session.get("username")
    return db.get_user(username) if username else None


def require_admin(user) -> None:
    if not user or user["role"] != "admin":
        raise HTTPException(status_code=403, detail="权限不足")


def is_staff(user) -> bool:
    return bool(user) and user["role"] in ("admin", "ops")


def csv_response(text: str, filename: str) -> StreamingResponse:
    body = ("\ufeff" + text).encode("utf-8")
    return StreamingResponse(
        io.BytesIO(body),
        media_type="text/csv; charset=utf-8",
        headers={"Content-Disposition": f'attachment; filename="{filename}"'},
    )


@app.get("/")
def index() -> RedirectResponse:
    return RedirectResponse("/resources", status_code=303)


# ---- 认证 ----

@app.get("/login", response_class=HTMLResponse)
def login_form(request: Request):
    if request.session.get("username"):
        return RedirectResponse("/resources", status_code=303)
    return templates.TemplateResponse(request, "login.html", {"user": None, "error": None})


@app.post("/login", response_class=HTMLResponse)
async def login(request: Request):
    form = await request.form()
    user = db.get_user(str(form.get("username", "")).strip())
    password = str(form.get("password", ""))
    if not user or not db.verify_password(password, user["password_hash"]):
        return templates.TemplateResponse(
            request, "login.html",
            {"user": None, "error": "用户名或密码错误"}, status_code=401,
        )
    request.session["username"] = user["username"]
    return RedirectResponse("/resources", status_code=303)


@app.get("/logout")
def logout(request: Request) -> RedirectResponse:
    request.session.clear()
    return RedirectResponse("/login", status_code=303)


# ---- 资源 ----

@app.get("/resources", response_class=HTMLResponse)
def resource_list(
    request: Request, q: str = "", type: str = "", status: str = "", department: str = ""
):
    rows = db.list_resources(q, type, status, department)
    return templates.TemplateResponse(request, "resources.html", {
        "user": current_user(request),
        "rows": rows,
        "q": q,
        "type": type,
        "status": status,
        "department": department,
        "types": db.TYPES,
        "statuses": db.STATUSES,
        "departments": db.list_departments(),
        "tags_of": db.tags_list,
        "flash": request.query_params.get("flash", ""),
    })


@app.get("/resources/new", response_class=HTMLResponse)
def resource_new(request: Request):
    user = current_user(request)
    if not is_staff(user):
        raise HTTPException(status_code=403, detail="权限不足")
    return templates.TemplateResponse(request, "resource_form.html", {
        "user": user,
        "resource": {},
        "errors": [],
        "types": db.TYPES,
        "statuses": db.STATUSES,
        "action": "/resources",
    })


@app.post("/resources", response_class=HTMLResponse)
async def resource_create(request: Request):
    user = current_user(request)
    if not is_staff(user):
        raise HTTPException(status_code=403, detail="权限不足")
    form = await request.form()
    data = {k: str(form.get(k, "")) for k in db.COLUMNS}
    actor = user["username"]
    try:
        resource_id = db.create_resource(data, actor)
    except db.ValidationError as exc:
        return templates.TemplateResponse(request, "resource_form.html", {
            "user": current_user(request),
            "resource": data,
            "errors": exc.errors,
            "types": db.TYPES,
            "statuses": db.STATUSES,
            "action": "/resources",
        }, status_code=400)
    return RedirectResponse(f"/resources/{resource_id}?flash=已创建", status_code=303)


@app.get("/resources/{resource_id}", response_class=HTMLResponse)
def resource_detail(request: Request, resource_id: int):
    resource = db.get_resource(resource_id)
    if not resource:
        return HTMLResponse("资源不存在", status_code=404)
    resource["tags"] = db.tags_list(resource["tags"])
    return templates.TemplateResponse(request, "resource_detail.html", {
        "user": current_user(request),
        "resource": resource,
        "logs": db.list_logs(resource_id),
        "flash": request.query_params.get("flash", ""),
        "error": request.query_params.get("error", ""),
    })


@app.get("/resources/{resource_id}/edit", response_class=HTMLResponse)
def resource_edit(request: Request, resource_id: int):
    user = current_user(request)
    if not is_staff(user):
        raise HTTPException(status_code=403, detail="权限不足")
    resource = db.get_resource(resource_id)
    if not resource:
        return HTMLResponse("资源不存在", status_code=404)
    return templates.TemplateResponse(request, "resource_form.html", {
        "user": user,
        "resource": resource,
        "errors": [],
        "types": db.TYPES,
        "statuses": db.STATUSES,
        "action": f"/resources/{resource_id}",
    })


@app.post("/resources/{resource_id}", response_class=HTMLResponse)
async def resource_update(request: Request, resource_id: int):
    user = current_user(request)
    if not is_staff(user):
        raise HTTPException(status_code=403, detail="权限不足")
    form = await request.form()
    data = {k: str(form.get(k, "")) for k in db.COLUMNS}
    actor = user["username"]
    try:
        changes = db.update_resource(resource_id, data, actor)
    except db.ValidationError as exc:
        return templates.TemplateResponse(request, "resource_form.html", {
            "user": current_user(request),
            "resource": data,
            "errors": exc.errors,
            "types": db.TYPES,
            "statuses": db.STATUSES,
            "action": f"/resources/{resource_id}",
        }, status_code=400)
    if changes is None:
        return HTMLResponse("资源不存在", status_code=404)
    return RedirectResponse(f"/resources/{resource_id}?flash=已保存", status_code=303)


@app.post("/resources/{resource_id}/delete")
def resource_delete(request: Request, resource_id: int) -> RedirectResponse:
    user = current_user(request)
    if not is_staff(user):
        raise HTTPException(status_code=403, detail="权限不足")
    db.delete_resource(resource_id, user["username"])
    return RedirectResponse("/resources?flash=已删除", status_code=303)


# ---- CSV ----

@app.get("/import/template")
def import_template(request: Request) -> StreamingResponse:
    if not is_staff(current_user(request)):
        raise HTTPException(status_code=403, detail="权限不足")
    buffer = io.StringIO()
    writer = csv.writer(buffer)
    writer.writerow(db.COLUMNS)
    writer.writerow([
        "srv-example", "物理服务器", "IDC", "", "2C4G", "10.0.0.1", "",
        "北京", "在用", "张三", "基础设施", "订单系统", "CC-01", "web;prod",
        "示例行，导入前可删除",
    ])
    return csv_response(buffer.getvalue(), "resource-template.csv")


@app.post("/import", response_class=HTMLResponse)
async def import_upload(request: Request):
    user = current_user(request)
    if not is_staff(user):
        raise HTTPException(status_code=403, detail="权限不足")
    form = await request.form()
    upload = form.get("file")
    if upload is None or not getattr(upload, "filename", ""):
        return templates.TemplateResponse(request, "import_result.html", {
            "user": current_user(request), "count": 0, "errors": ["请选择 CSV 文件"],
        }, status_code=400)
    try:
        text = (await upload.read()).decode("utf-8-sig")
        rows = list(csv.DictReader(io.StringIO(text)))
    except (UnicodeDecodeError, csv.Error):
        return templates.TemplateResponse(request, "import_result.html", {
            "user": current_user(request), "count": 0,
            "errors": ["文件无法解析，请使用 UTF-8 编码的 CSV"],
        }, status_code=400)
    if not rows:
        return templates.TemplateResponse(request, "import_result.html", {
            "user": current_user(request), "count": 0, "errors": ["文件中没有数据行"],
        }, status_code=400)
    try:
        count = db.import_csv(rows, current_user(request)["username"])
    except db.ValidationError as exc:
        return templates.TemplateResponse(request, "import_result.html", {
            "user": current_user(request), "count": 0, "errors": exc.errors,
        }, status_code=400)
    return templates.TemplateResponse(request, "import_result.html", {
        "user": current_user(request), "count": count, "errors": [],
    })


@app.get("/export")
def export_csv(
    request: Request, q: str = "", type: str = "", status: str = "", department: str = ""
) -> StreamingResponse:
    rows = db.list_resources(q, type, status, department)
    buffer = io.StringIO()
    writer = csv.writer(buffer)
    writer.writerow(db.COLUMNS)
    for row in rows:
        writer.writerow([row[c] for c in db.COLUMNS])
    return csv_response(buffer.getvalue(), "resources.csv")


# ---- 用户管理 ----

@app.get("/users", response_class=HTMLResponse)
def users_page(request: Request):
    user = current_user(request)
    require_admin(user)
    return templates.TemplateResponse(request, "users.html", {
        "user": user, "users": db.list_users(), "error": None,
    })


@app.post("/users", response_class=HTMLResponse)
async def user_create(request: Request):
    user = current_user(request)
    require_admin(user)
    form = await request.form()
    username = str(form.get("username", "")).strip()
    password = str(form.get("password", ""))
    role = str(form.get("role", "ops"))
    if role not in db.ROLES or not username or len(password) < 6:
        return templates.TemplateResponse(request, "users.html", {
            "user": user, "users": db.list_users(),
            "error": "用户名不能为空，密码至少 6 位，角色只能是 admin / ops / requester",
        }, status_code=400)
    try:
        db.create_user(username, password, role)
    except Exception as exc:  # 唯一约束冲突
        return templates.TemplateResponse(request, "users.html", {
            "user": user, "users": db.list_users(),
            "error": f"创建失败: {exc}",
        }, status_code=400)
    return RedirectResponse("/users", status_code=303)


# ---- 工单 ----

def _ticket_for_user(request: Request, ticket_id: int):
    user = current_user(request)
    ticket = db.get_ticket(ticket_id)
    if not ticket:
        raise HTTPException(status_code=404, detail="工单不存在")
    if user["role"] == "requester" and ticket["requester"] != user["username"]:
        raise HTTPException(status_code=403, detail="权限不足")
    return user, ticket


def back_to_ticket(ticket_id: int, message: str, error: bool = False) -> RedirectResponse:
    key = "error" if error else "flash"
    return RedirectResponse(f"/tickets/{ticket_id}?{key}={quote(message)}", status_code=303)


@app.get("/tickets", response_class=HTMLResponse)
def ticket_list(request: Request, status: str = "", type: str = ""):
    user = current_user(request)
    requester = user["username"] if user["role"] == "requester" else None
    return templates.TemplateResponse(request, "tickets.html", {
        "user": user,
        "tickets": db.list_tickets(requester, status, type),
        "status": status,
        "type": type,
        "statuses": db.TICKET_STATUSES,
        "types": db.TICKET_TYPES,
        "flash": request.query_params.get("flash", ""),
    })


@app.get("/tickets/new", response_class=HTMLResponse)
def ticket_new(request: Request):
    return templates.TemplateResponse(request, "ticket_form.html", {
        "user": current_user(request),
        "errors": [],
        "data": {},
        "types": db.TYPES,
    })


@app.post("/tickets", response_class=HTMLResponse)
async def ticket_create(request: Request):
    user = current_user(request)
    form = await request.form()
    data = {
        k: str(form.get(k, ""))
        for k in ("department", "resource_type", "spec", "quantity", "purpose", "due_date")
    }
    try:
        ticket_id = db.create_application(data, user["username"])
    except db.ValidationError as exc:
        return templates.TemplateResponse(request, "ticket_form.html", {
            "user": user, "errors": exc.errors, "data": data, "types": db.TYPES,
        }, status_code=400)
    return RedirectResponse(f"/tickets/{ticket_id}?flash=已提交", status_code=303)


@app.get("/tickets/{ticket_id}", response_class=HTMLResponse)
def ticket_detail(request: Request, ticket_id: int):
    user, ticket = _ticket_for_user(request, ticket_id)
    idle_resources = []
    if ticket["type"] == "申请" and ticket["status"] == "处理中" and is_staff(user):
        idle_resources = db.list_resources(status="空闲")
    return templates.TemplateResponse(request, "ticket_detail.html", {
        "user": user,
        "ticket": ticket,
        "logs": db.list_ticket_logs(ticket_id),
        "idle_resources": idle_resources,
        "flash": request.query_params.get("flash", ""),
        "error": request.query_params.get("error", ""),
    })


@app.post("/tickets/{ticket_id}/approve")
def ticket_approve(request: Request, ticket_id: int) -> RedirectResponse:
    user = current_user(request)
    require_admin(user)
    try:
        db.approve_ticket(ticket_id, user["username"])
    except db.ValidationError as exc:
        return back_to_ticket(ticket_id, "；".join(exc.errors), error=True)
    return back_to_ticket(ticket_id, "已通过审批")


@app.post("/tickets/{ticket_id}/reject")
async def ticket_reject(request: Request, ticket_id: int) -> RedirectResponse:
    user = current_user(request)
    require_admin(user)
    form = await request.form()
    try:
        db.reject_ticket(ticket_id, user["username"], str(form.get("reason", "")))
    except db.ValidationError as exc:
        return back_to_ticket(ticket_id, "；".join(exc.errors), error=True)
    return back_to_ticket(ticket_id, "已驳回")


@app.post("/tickets/{ticket_id}/start")
def ticket_start(request: Request, ticket_id: int) -> RedirectResponse:
    user = current_user(request)
    if not is_staff(user):
        raise HTTPException(status_code=403, detail="权限不足")
    try:
        db.start_ticket(ticket_id, user["username"])
    except db.ValidationError as exc:
        return back_to_ticket(ticket_id, "；".join(exc.errors), error=True)
    return back_to_ticket(ticket_id, "已开始处理")


@app.post("/tickets/{ticket_id}/fulfill")
async def ticket_fulfill(request: Request, ticket_id: int) -> RedirectResponse:
    user = current_user(request)
    if not is_staff(user):
        raise HTTPException(status_code=403, detail="权限不足")
    form = await request.form()
    raw = form.get("resource_id")
    try:
        resource_id = int(raw) if raw else None
    except (TypeError, ValueError):
        return back_to_ticket(ticket_id, "资源编号无效", error=True)
    try:
        db.fulfill_ticket(ticket_id, user["username"], resource_id)
    except db.ValidationError as exc:
        return back_to_ticket(ticket_id, "；".join(exc.errors), error=True)
    return back_to_ticket(ticket_id, "工单已完成")


@app.post("/tickets/{ticket_id}/cancel")
def ticket_cancel(request: Request, ticket_id: int) -> RedirectResponse:
    user = current_user(request)
    ticket = db.get_ticket(ticket_id)
    if not ticket:
        raise HTTPException(status_code=404, detail="工单不存在")
    if user["role"] != "admin" and ticket["requester"] != user["username"]:
        raise HTTPException(status_code=403, detail="权限不足")
    try:
        db.cancel_ticket(ticket_id, user["username"])
    except db.ValidationError as exc:
        return back_to_ticket(ticket_id, "；".join(exc.errors), error=True)
    return back_to_ticket(ticket_id, "已取消")


@app.post("/resources/{resource_id}/release")
def resource_release(request: Request, resource_id: int) -> RedirectResponse:
    user = current_user(request)
    try:
        ticket_id = db.create_release(resource_id, user["username"])
    except db.ValidationError as exc:
        return RedirectResponse(
            f"/resources/{resource_id}?error={quote('；'.join(exc.errors))}",
            status_code=303,
        )
    return RedirectResponse(f"/tickets/{ticket_id}?flash=回收工单已创建", status_code=303)


if __name__ == "__main__":
    if len(sys.argv) >= 4 and sys.argv[1] == "init-admin":
        db.init_db()
        print(f"admin {sys.argv[2]}: {db.init_admin(sys.argv[2], sys.argv[3])}")
    else:
        print("用法: python app.py init-admin <用户名> <密码>")
