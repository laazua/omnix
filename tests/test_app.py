import csv
import io

import pytest
from fastapi.testclient import TestClient

import app as app_module
import db


@pytest.fixture()
def client(tmp_path):
    db.DB_PATH = tmp_path / "test.db"
    db.init_db()
    db.create_user("admin", "adminpw", "admin")
    db.create_user("ops", "opspw", "ops")
    with TestClient(app_module.app) as c:
        yield c


def login(client, username="admin", password="adminpw"):
    return client.post("/login", data={"username": username, "password": password})


def resource_form(name="srv1", **overrides):
    data = {
        "name": name,
        "type": "物理服务器",
        "status": "在用",
        "owner": "张三",
        "department": "基础设施",
        "ip": "10.0.0.1",
        "tags": "web;prod",
    }
    data.update(overrides)
    return data


def create(client, name="srv1", **overrides):
    return client.post("/resources", data=resource_form(name, **overrides))


def test_login_required_redirects(client):
    response = client.get("/resources", follow_redirects=False)
    assert response.status_code == 303
    assert response.headers["location"] == "/login"


def test_login_success_and_logout(client):
    response = login(client)
    assert response.status_code == 200
    assert "资源台账" in response.text
    client.get("/logout")
    response = client.get("/resources", follow_redirects=False)
    assert response.status_code == 303


def test_create_and_duplicate_name(client):
    login(client)
    response = create(client, "srv1")
    assert response.status_code == 200
    assert "srv1" in response.text
    response = create(client, "srv1")
    assert response.status_code == 400
    assert "名称已存在" in response.text


def test_missing_required_field(client):
    login(client)
    response = client.post(
        "/resources", data={"name": "x", "type": "物理服务器", "status": "在用"}
    )
    assert response.status_code == 400
    assert "缺少必填字段" in response.text
    assert db.list_resources() == []


def test_search_and_combination_filter(client):
    login(client)
    create(client, "web01", type="云主机", department="业务", owner="李四")
    create(client, "db01", type="数据库", department="基础设施", owner="王五", tags="db")

    response = client.get("/resources", params={"q": "web"})
    assert "web01" in response.text
    assert "db01" not in response.text

    response = client.get(
        "/resources", params={"type": "数据库", "department": "基础设施"}
    )
    assert "db01" in response.text
    assert "web01" not in response.text

    response = client.get("/resources", params={"q": "不存在"})
    assert "没有符合条件的资源" in response.text


def test_template_columns(client):
    login(client)
    response = client.get("/import/template")
    assert response.status_code == 200
    assert response.content.startswith(b"\xef\xbb\xbf")
    header = next(csv.reader(io.StringIO(response.content.decode("utf-8-sig"))))
    assert header == db.COLUMNS


def test_import_valid_and_atomic(client):
    login(client)
    out = io.StringIO()
    writer = csv.writer(out)
    writer.writerow(db.COLUMNS)
    writer.writerow(
        ["srv-a", "物理服务器", "", "", "2C4G", "10.0.0.9", "", "北京",
         "在用", "张三", "基础设施", "", "", "web", ""]
    )
    response = client.post(
        "/import", files={"file": ("a.csv", out.getvalue().encode("utf-8"), "text/csv")}
    )
    assert response.status_code == 200
    assert "成功导入 1 条" in response.text

    out2 = io.StringIO()
    writer2 = csv.writer(out2)
    writer2.writerow(db.COLUMNS)
    writer2.writerow(
        ["srv-b", "物理服务器", "", "", "", "", "", "", "在用", "张三", "基础设施", "", "", "", ""]
    )
    writer2.writerow(
        ["srv-a", "物理服务器", "", "", "", "", "", "", "在用", "张三", "基础设施", "", "", "", ""]
    )
    response = client.post(
        "/import", files={"file": ("b.csv", out2.getvalue().encode("utf-8"), "text/csv")}
    )
    assert response.status_code == 400
    assert "名称已存在" in response.text
    names = {row["name"] for row in db.list_resources()}
    assert names == {"srv-a"}


def test_export_filtered(client):
    login(client)
    create(client, "web01", type="云主机")
    create(client, "db01", type="数据库")
    response = client.get("/export", params={"type": "数据库"})
    assert response.status_code == 200
    rows = list(csv.DictReader(io.StringIO(response.content.decode("utf-8-sig"))))
    assert [row["name"] for row in rows] == ["db01"]


def test_logs_recorded_and_survive_delete(client):
    login(client)
    create(client, "srv1")
    resource_id = db.list_resources()[0]["id"]

    client.post(f"/resources/{resource_id}", data=resource_form("srv1", owner="李四"))
    logs = db.list_logs(resource_id)
    update_log = next(log for log in logs if log["action"] == "update")
    assert update_log["changes"]["owner"] == {"from": "张三", "to": "李四"}

    client.post(f"/resources/{resource_id}/delete")
    assert db.get_resource(resource_id) is None
    logs = db.list_logs(resource_id)
    assert [log["action"] for log in logs].count("delete") == 1
    assert len(logs) >= 3

    response = client.get(f"/resources/{resource_id}")
    assert response.status_code == 404


def test_ops_cannot_manage_users(client):
    login(client, "ops", "opspw")
    response = client.get("/users")
    assert response.status_code == 403


def test_admin_can_create_user(client):
    login(client)
    response = client.post(
        "/users", data={"username": "alice", "password": "secret1", "role": "ops"}
    )
    assert response.status_code == 200
    response = login(client, "alice", "secret1")
    assert response.status_code == 200
