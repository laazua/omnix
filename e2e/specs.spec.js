const { test, expect } = require('@playwright/test');

async function login(page, username, password, expected = /\/home$/) {
  await page.context().clearCookies();
  await page.goto('/login');
  await page.fill('input[name="username"]', username);
  await page.fill('input[name="password"]', password);
  await page.getByRole('button', { name: '登录' }).click();
  await page.waitForURL(expected);
}

async function createUser(page, username, password, roleCode) {
  await page.goto('/users');
  await page.getByRole('button', { name: '新增用户' }).click();
  await page.locator('input[name="username"]').fill(username);
  await page.locator('input[name="password"]').fill(password);
  await page.locator('.collapse-picker-head').click();
  await page.locator(`input[name="roles"][value="${roleCode}"]`).check();
  await page.getByRole('button', { name: '创建' }).click();
  await expect(page.getByRole('cell', { name: username })).toBeVisible();
}

async function createResource(page, data) {
  await page.goto('/resources/new');
  await page.locator('input[name="name"]').fill(data.name);
  await page.locator('select[name="type"]').selectOption(data.type || '物理服务器');
  await page.locator('select[name="status"]').selectOption(data.status || '空闲');
  await page.locator('input[name="owner"]').fill(data.owner || '张三');
  await page.locator('input[name="department"]').fill(data.department || '基础设施');
  if (data.spec) await page.locator('input[name="spec"]').fill(data.spec);
  if (data.ip) await page.locator('input[name="ip"]').fill(data.ip);
  if (data.tags) await page.locator('input[name="tags"]').fill(data.tags);
  await page.getByRole('button', { name: '保存' }).click();
  await page.waitForURL(/\/resources\/\d+/);
  return Number(page.url().match(/\/resources\/(\d+)/)[1]);
}

async function submitTicket(page, data) {
  await page.goto('/tickets/new');
  await page.locator('select[name="resource_type"]').selectOption(data.resourceType || '云主机');
  await page.locator('input[name="spec"]').fill(data.spec || '2C4G');
  await page.locator('input[name="quantity"]').fill(data.quantity || '1');
  await page.locator('input[name="department"]').fill(data.department || '业务');
  await page.locator('textarea[name="purpose"]').fill(data.purpose);
  await page.getByRole('button', { name: '提交申请' }).click();
  await page.waitForURL(/\/tickets\/\d+/);
  return Number(page.url().match(/\/tickets\/(\d+)/)[1]);
}

test.describe.serial('Omnix 资源台账与工单', () => {
  test('未登录访问跳转到登录页', async ({ page }) => {
    await page.goto('/resources');
    await expect(page).toHaveURL(/\/login$/);
    await expect(page.getByRole('heading', { name: '登录' })).toBeVisible();
  });

  test('顶栏全屏按钮可切换', async ({ page }) => {
    await login(page, 'admin', 'Str0ng!Pass1');
    const btn = page.getByRole('button', { name: '全屏', exact: true });
    await expect(btn).toBeVisible();
    await btn.click();
    const exited = page.getByRole('button', { name: '退出全屏', exact: true });
    if (await exited.isVisible().catch(() => false)) {
      await expect.poll(() => page.evaluate(() => !!document.fullscreenElement)).toBe(true);
      await exited.click();
      await expect(btn).toBeVisible();
    } else {
      await expect(btn).toBeVisible();
    }
  });

  test('管理员创建运维与申请人账号', async ({ page }) => {
    await login(page, 'admin', 'Str0ng!Pass1');
    await expect(page.getByRole('heading', { name: '首页' })).toBeVisible();
    await createUser(page, 'ops1', 'Test!Pass99', 'ops');
    await createUser(page, 'req1', 'Test!Pass99', 'requester');
    await createUser(page, 'req2', 'Test!Pass99', 'requester');
    await expect(page.getByRole('cell', { name: '运维', exact: true })).toHaveCount(1);
  });

  test('角色权限配置生效：仅首页角色隐藏菜单并拦截直访', async ({ page }) => {
    await login(page, 'admin', 'Str0ng!Pass1');
    await page.goto('/roles');
    await page.getByRole('button', { name: '新增角色' }).click();
    await page.getByLabel('角色名称').fill('仅首页');
    await page.getByLabel('角色编码').fill('homeonly');
    await page.locator('.collapse-picker-head', { hasText: '未选择权限' }).click();
    await page.locator('.perm-group-head', { hasText: 'home' }).first().click();
    await page.locator('input[name="permissions"][value="home"]').check();
    await page.getByRole('button', { name: '创建' }).click();
    await expect(page.getByRole('cell', { name: 'homeonly' })).toBeVisible();

    await createUser(page, 'limited', 'Test!Pass99', 'homeonly');
    await login(page, 'limited', 'Test!Pass99', /\/home$/);
    await expect(page).toHaveURL(/\/home$/);
    await expect(page.getByText('资源管理')).toHaveCount(0);
    await expect(page.getByText('系统管理')).toHaveCount(0);
    await page.goto('/resources');
    await expect(page).toHaveURL(/\/home$/);
  });

  test('新增资源、重复名称提示与缺失字段校验', async ({ page }) => {
    await login(page, 'admin', 'Str0ng!Pass1');
    const id = await createResource(page, { name: 'idle-01', spec: '4C8G', tags: 'web;prod' });
    await expect(page.getByRole('heading', { name: 'idle-01' })).toBeVisible();
    await expect(page.locator('.flash')).toContainText('已创建');
    await expect(page.locator('.logs')).toContainText('创建');

    await page.goto('/resources/new');
    await page.locator('input[name="name"]').fill('idle-01');
    await page.locator('select[name="type"]').selectOption('物理服务器');
    await page.locator('select[name="status"]').selectOption('空闲');
    await page.locator('input[name="owner"]').fill('张三');
    await page.locator('input[name="department"]').fill('基础设施');
    await page.getByRole('button', { name: '保存' }).click();
    await expect(page.locator('.flash')).toContainText('名称与已有资源重复');
    // 清理重复记录，避免影响后续用例
    await page.getByRole('button', { name: '删除' }).click();
    await page.getByRole('dialog').getByRole('button', { name: '删除' }).click();
    await page.waitForURL(/\/resources/);

    await page.goto('/resources/new');
    await page.locator('input[name="name"]').fill('missing-owner');
    await page.locator('select[name="type"]').selectOption('物理服务器');
    await page.locator('select[name="status"]').selectOption('空闲');
    await page.locator('input[name="department"]').fill('基础设施');
    // 绕过浏览器 required，验证服务端校验
    await page.locator('input[name="owner"]').evaluate((el) => el.removeAttribute('required'));
    await page.getByRole('button', { name: '保存' }).click();
    await expect(page.locator('.error-list')).toContainText('缺少必填字段');

    await page.goto(`/resources/${id}`);
    await expect(page.getByText('web', { exact: true })).toBeVisible();
  });

  test('关键词搜索、组合筛选与无结果空状态', async ({ page }) => {
    await login(page, 'admin', 'Str0ng!Pass1');
    await createResource(page, {
      name: 'cloud-01', type: '云主机', status: '在用', owner: '李四',
      department: '基础设施', ip: '10.0.0.11',
    });
    await createResource(page, {
      name: 'db-01', type: '数据库', status: '在用', owner: '王五',
      department: '业务', ip: '10.0.0.12', tags: 'db',
    });

    await page.goto('/resources');
    await page.locator('input[name="q"]').fill('cloud');
    await page.waitForURL(/q=cloud/);
    await expect(page.getByRole('link', { name: 'cloud-01' })).toBeVisible();
    await expect(page.getByRole('link', { name: 'db-01' })).toHaveCount(0);

    await page.goto('/resources');
    await page.locator('select[name="type"]').selectOption('云主机');
    await page.waitForURL(/type=/);
    await page.locator('select[name="status"]').selectOption('在用');
    await page.waitForURL(/status=/);
    await page.locator('select[name="department"]').selectOption('基础设施');
    await page.waitForURL(/department=/);
    await expect(page.getByRole('link', { name: 'cloud-01' })).toBeVisible();
    await expect(page.getByRole('link', { name: 'db-01' })).toHaveCount(0);

    await page.goto('/resources?q=不存在');
    await expect(page.getByText('没有符合条件的资源')).toBeVisible();
  });

  test('CSV 模板下载、合法导入与错误文件原子拒绝', async ({ page }) => {
    await login(page, 'admin', 'Str0ng!Pass1');

    const header = 'name,type,provider,external_id,spec,ip,private_ip,region,status,owner,department,business_system,cost_center,tags,notes\n';
    await page.goto('/resources');
    await expect(page.getByRole('link', { name: '新增资源' })).toBeVisible();
    await page.locator('.more-menu > summary').click();
    await expect(page.getByRole('button', { name: '同步云资源' })).toBeVisible();
    await page.getByRole('button', { name: '同步云资源' }).click();
    await expect(page.getByRole('heading', { name: '同步云资源' })).toBeVisible();
    await expect(page.locator('dialog.import-dialog select')).toContainText('全部启用账号');
    await page.getByRole('button', { name: '取消' }).click();
    await page.locator('.more-menu > summary').click();
    await page.getByRole('button', { name: '导入 CSV' }).click();
    await page.locator('dialog.import-dialog input[type="file"]').setInputFiles({
      name: 'ok.csv', mimeType: 'text/csv',
      buffer: Buffer.from(header + 'csv-a,物理服务器,,,,,,,在用,张三,基础设施,,,,,\n'),
    });
    await page.getByRole('button', { name: '确认导入' }).click();
    await expect(page.getByText('成功导入 1 条资源')).toBeVisible();

    await page.goto('/resources');
    await page.locator('.more-menu > summary').click();
    await page.getByRole('button', { name: '导入 CSV' }).click();
    await page.locator('dialog.import-dialog input[type="file"]').setInputFiles({
      name: 'bad.csv', mimeType: 'text/csv',
      buffer: Buffer.from(
        header +
        'csv-b,物理服务器,阿里云,i-dup,,,,,在用,张三,基础设施,,,,,\n' +
        'csv-a2,物理服务器,阿里云,i-dup,,,,,在用,张三,基础设施,,,,,\n' +
        'csv-c,物理服务器,,,,,,,,基础设施,,,,,\n'
      ),
    });
    await page.getByRole('button', { name: '确认导入' }).click();
    await expect(page.getByText('导入失败，未写入任何数据。')).toBeVisible();
    await expect(page.locator('dialog.import-dialog table.logs')).toContainText('云资源重复');
    await expect(page.locator('dialog.import-dialog table.logs')).toContainText('缺少必填字段');

    await page.goto('/resources?q=csv-b');
    await expect(page.getByText('没有符合条件的资源')).toBeVisible();
  });

  test('编辑资源记录变更日志，删除资源后从列表移除', async ({ page }) => {
    await login(page, 'admin', 'Str0ng!Pass1');
    const id = await createResource(page, { name: 'edit-01' });

    await page.goto(`/resources/${id}/edit`);
    await page.locator('input[name="owner"]').fill('李四');
    await page.getByRole('button', { name: '保存' }).click();
    await expect(page.getByRole('heading', { name: 'edit-01' })).toBeVisible();
    await expect(page.getByText('李四').first()).toBeVisible();
    await expect(page.locator('.logs')).toContainText('修改');
    await expect(page.locator('.logs')).toContainText('张三 → 李四');

    const delID = await createResource(page, { name: 'del-01' });
    await page.goto(`/resources/${delID}`);
    await page.getByRole('button', { name: '删除' }).click();
    await page.getByRole('dialog').getByRole('button', { name: '删除' }).click();
    await expect(page).toHaveURL(/\/resources\?flash=/);
    await expect(page.getByRole('link', { name: 'del-01' })).toHaveCount(0);

    await page.goto(`/resources/${delID}`);
    await expect(page.getByText('资源不存在')).toBeVisible();
  });

  test('申请-审批-处理-分配全流程', async ({ page }) => {
    await login(page, 'req1', 'Test!Pass99');
    const ticketID = await submitTicket(page, { purpose: 'E2E 申请', resourceType: '云主机' });
    await expect(page.locator('.badge.status-待审批')).toBeVisible();
    await expect(page.getByText('E2E 申请', { exact: true })).toBeVisible();

    await login(page, 'admin', 'Str0ng!Pass1');
    await page.goto(`/tickets/${ticketID}`);
    await page.getByRole('button', { name: '通过审批' }).click();
    await expect(page.locator('.badge.status-待处理')).toBeVisible();

    await login(page, 'ops1', 'Test!Pass99');
    await page.goto(`/tickets/${ticketID}`);
    await page.getByRole('button', { name: '开始处理' }).click();
    await expect(page.locator('.badge.status-处理中')).toBeVisible();

    const idleValue = await page.locator('select[name="resource_id"] option', { hasText: 'idle-01' }).getAttribute('value');
    await page.locator('select[name="resource_id"]').selectOption(idleValue);
    await page.getByRole('button', { name: '完成分配' }).click();
    await expect(page.locator('.badge.status-已完成').first()).toBeVisible();
    await expect(page.locator('.logs')).toContainText('审批通过');
    await expect(page.locator('.logs')).toContainText('开始处理');
    await expect(page.locator('.logs')).toContainText('完成');

    const resourceLink = page.locator('a', { hasText: /资源 #/ });
    await resourceLink.click();
    await expect(page.locator('.badge.status-在用').first()).toBeVisible();
  });

  test('资源回收工单完成，资源回到空闲', async ({ page }) => {
    await login(page, 'req1', 'Test!Pass99');
    await page.goto('/resources?q=idle-01');
    await page.getByRole('link', { name: 'idle-01' }).click();
    await page.getByRole('button', { name: '申请回收' }).click();
    await page.waitForURL(/\/tickets\/\d+/);
    const releaseID = Number(page.url().match(/\/tickets\/(\d+)/)[1]);
    await expect(page.locator('.badge.status-待处理')).toBeVisible();

    await login(page, 'ops1', 'Test!Pass99');
    await page.goto(`/tickets/${releaseID}`);
    await page.getByRole('button', { name: '开始处理' }).click();
    await page.getByRole('button', { name: '完成回收' }).click();
    await expect(page.locator('.badge.status-已完成').first()).toBeVisible();

    await page.goto('/resources?q=idle-01');
    await page.getByRole('link', { name: 'idle-01' }).click();
    await expect(page.locator('.badge.status-空闲').first()).toBeVisible();
    await expect(page.getByRole('button', { name: '申请回收' })).toHaveCount(0);
  });

  test('申请人权限：只读资源、工单隔离、取消自己的工单', async ({ page }) => {
    await login(page, 'req1', 'Test!Pass99');
    await page.goto('/resources');
    await expect(page.getByRole('link', { name: '新增资源' })).toHaveCount(0);
    await expect(page.locator('.more-menu')).toHaveCount(0);
    await expect(page.getByText(/最近同步/)).toHaveCount(0);
    const forbidden = await page.request.post('/api/resources', { data: {name:'x',type:'物理服务器',status:'空闲',owner:'o',department:'d'} });
    expect(forbidden.status()).toBe(403);

    // req2 提交工单（独立浏览器上下文，避免共享 Cookie）
    const ctx2 = await page.context().browser().newContext();
    const req2Page = await ctx2.newPage();
    await login(req2Page, 'req2', 'Test!Pass99');
    const otherTicket = await submitTicket(req2Page, { purpose: 'REQ2 私有工单', resourceType: '数据库' });
    await ctx2.close();

    await page.goto('/tickets');
    await expect(page.getByText('REQ2 私有工单')).toHaveCount(0);
    await page.goto(`/tickets/${otherTicket}`);
    await expect(page.getByText('无权限')).toBeVisible();
    const crossCancel = await page.request.post(`/api/tickets/${otherTicket}/cancel`, { data: {} });
    expect(crossCancel.status()).toBe(403);

    const ownID = await submitTicket(page, { purpose: 'REQ1 可取消', resourceType: '其他' });
    await page.goto(`/tickets/${ownID}`);
    await page.getByRole('button', { name: '取消工单' }).click();
    await expect(page.locator('.badge.status-已取消')).toBeVisible();
    await expect(page.locator('.logs')).toContainText('取消');
  });

  test('运维不能访问用户管理', async ({ page }) => {
    await login(page, 'ops1', 'Test!Pass99');
    const resp = await page.request.get('/api/users');
    expect(resp.status()).toBe(403);
  });

  test('资源操作深链跳转与审计', async ({ page }) => {
    await login(page, 'admin', 'Str0ng!Pass1');

    await page.goto('/resources?q=cloud-01');
    await page.getByRole('link', { name: 'cloud-01' }).click();
    await expect(page.getByRole('button', { name: '打开控制台' })).toBeVisible();
    await page.getByRole('button', { name: '打开控制台' }).click();
    await page.waitForURL(/opened=cloud-01/);
    await expect(page).toHaveURL(/opened=cloud-01/);

    // 触发后应写入审计记录
    const { execSync } = require('child_process');
    const db = require('path').resolve(__dirname, '.sandbox/omnix.db');
    const out = execSync(
      `python3 -c "import sqlite3; c=sqlite3.connect('${db}'); print(c.execute('select action_name,status,target_url from action_log order by id desc limit 1').fetchone())"`,
      { encoding: 'utf8' }
    ).trim();
    expect(out).toContain('打开控制台');
    expect(out).toContain('success');
    expect(out).toContain('opened=cloud-01');

    // 详情页可见操作审计
    await page.goto('/resources?q=cloud-01');
    await page.getByRole('link', { name: 'cloud-01' }).click();
    await expect(page.getByRole('heading', { name: '操作审计' })).toBeVisible();
    await expect(page.locator('body')).toContainText('打开控制台');
    await expect(page.locator('body')).toContainText('success');
    await expect(page.locator('body')).toContainText('opened=cloud-01');

    // webhook 操作触发后显示结果与审计
    await expect(page.getByRole('button', { name: '触发部署' })).toBeVisible();
    await page.getByRole('button', { name: '触发部署' }).click();
    await page.waitForURL(/\/resources\/\d+/);
    await expect(page.locator('.flash')).toContainText('触发部署');
    await expect(page.locator('.flash')).toContainText('已触发');
    await page.waitForTimeout(500);
    await page.reload();
    await expect(page.getByRole('heading', { name: '操作审计' })).toBeVisible();
    await expect(page.locator('body')).toContainText('触发部署');
    await expect(page.locator('body')).toContainText('success');

    // 无匹配模板的资源不显示操作入口
    await page.goto('/resources?q=idle-01');
    await page.getByRole('link', { name: 'idle-01' }).click();
    await expect(page.getByRole('button', { name: '打开控制台' })).toHaveCount(0);
    await expect(page.getByRole('button', { name: '触发部署' })).toHaveCount(0);
  });

  test('编辑发布任务时回显已选 Playbook 并支持切换', async ({ page }) => {
    await login(page, 'admin', 'Str0ng!Pass1');
    const resourceID = await createResource(page, {
      name: 'release-host-e2e', type: '云主机', status: '空闲', owner: '张三',
      department: '基础设施', ip: '10.0.0.31',
    });
    const me = await (await page.request.get('/api/me')).json();
    const headers = { 'X-CSRF-Token': me.csrf };
    const content = '---\n- hosts: all\n  gather_facts: false\n  tasks: []\n';
    for (const name of ['e2e-release-a.yaml', 'e2e-release-b.yaml']) {
      const resp = await page.request.put(`/api/release/playbooks/${name}`, { headers, data: { content } });
      expect(resp.ok()).toBeTruthy();
    }
    const credResp = await page.request.post('/api/release/credentials', {
      headers,
      data: { name: 'e2e-release-cred', type: 'ssh', auth_type: 'password', username: 'root', port: 22, secret: 'pw' },
    });
    expect(credResp.ok()).toBeTruthy();
    const cred = await credResp.json();
    const taskResp = await page.request.post('/api/release/tasks', {
      headers,
      data: {
        name: 'e2e-release-task', type: 'ansible_host', credential_id: cred.id,
        resource_ids: [resourceID],
        config: { playbook: 'e2e-release-a.yaml', ansible_bin: 'ansible-playbook', extra_vars: '{}' },
      },
    });
    expect(taskResp.ok()).toBeTruthy();
    const task = await taskResp.json();

    await page.goto('/pipelines');
    await page.getByRole('link', { name: 'e2e-release-task' }).click();
    const input = page.locator('.pb-select-input');
    await expect(input).toHaveValue('e2e-release-a.yaml');
    await input.focus();
    await expect(input).toHaveValue('e2e-release-a.yaml');
    await expect(page.locator('.pb-suggest-item', { hasText: 'e2e-release-b.yaml' })).toBeVisible();

    await input.fill('无匹配');
    await page.locator('.drawer-title').click();
    await expect(input).toHaveValue('e2e-release-a.yaml');

    await input.focus();
    await input.fill('e2e');
    await page.locator('.pb-suggest-item', { hasText: 'e2e-release-b.yaml' }).click();
    await expect(input).toHaveValue('e2e-release-b.yaml');
    await page.getByRole('button', { name: '保存修改' }).click();
    await expect(page.locator('.flash')).toContainText(`任务已更新 #${task.id}`);

    await page.getByRole('link', { name: 'e2e-release-task' }).click();
    await expect(page.locator('.pb-select-input')).toHaveValue('e2e-release-b.yaml');
  });
});
