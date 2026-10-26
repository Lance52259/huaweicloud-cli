# ListDesktopVersion

根据agent版本号、操作系统类型、桌面名称、用户名等条件查询桌面版本信息列表，支持分页查询。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktops/list-by-version`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent_version
    required    string    query    桌面agent版本号（精确匹配）。
  --os_type
    required    string    query    桌面操作系统类型。
  --desktop_id
    optional    string    query    桌面ID。
  --desktop_name
    optional    string    query    桌面名称（支持模糊匹配）。
  --limit
    optional    integer    query    用于分页查询，每页数量，默认10，最大100。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --username
    optional    string    query    用户名（支持模糊匹配）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ListDesktopVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktopVersion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_version": "value",
    "desktop_id": "value",
    "desktop_name": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "username": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ListDesktopVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  desktops.[N].desktop_id
    string    桌面id。
  desktops.[N].sid
    string    桌面sid。
  desktops.[N].desktop_name
    string    桌面名称。
  desktops.[N].username
    string    用户名。
  desktops.[N].status
    string    桌面状态。
  desktops.[N].task_status
    string    桌面执行任务状态。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desktops": [
    {
      "desktop_id": "desktop-id-001",
      "desktop_name": "Office-Desktop-01",
      "sid": "desktop-001",
      "status": "ACTIVE",
      "task_status": "",
      "username": "user01"
    },
    {
      "desktop_id": "desktop-id-002",
      "desktop_name": "Office-Desktop-02",
      "sid": "desktop-001",
      "status": "ACTIVE",
      "task_status": "",
      "username": "user02"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
