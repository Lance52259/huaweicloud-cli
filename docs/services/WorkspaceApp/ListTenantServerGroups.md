# ListTenantServerGroups

查询租户服务器组基础信息列表(用于创建应用组时绑定服务器组)。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-server-groups/actions/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_type
    optional    string    query    应用组类型：
    * `SESSION_DESKTOP_APP` - 会话桌面app
    * `COMMON_APP` - 普通app
  --is_secondary_server_group
    optional    string    query    是否为备服务器组，不传默认查所有：
    true : 是备服务器组。
    false: 主服务器组，默认。
  --limit
    optional    integer    query    查询的数量，值区间[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --sever_group_name
    optional    string    query    服务器组名称。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListTenantServerGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListTenantServerGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_type": "value",
    "is_secondary_server_group": "value",
    "limit": 1,
    "offset": 1,
    "sever_group_name": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListTenantServerGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N]
    array<string>    分页查询分组信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "app_group_count": "1",
      "app_type": "SESSION_DESKTOP_APP",
      "create_time": "2022-03-07T10:40:43.858Z",
      "description": "XXX公司 软件开发应用服务器组。",
      "enterprise_project_id": "0",
      "extra_session_size": 1,
      "extra_session_type": "CPU",
      "id": "1",
      "image_id": "a6ea73e0-9f4b-11ec-b909-0242ac120002",
      "is_vdi": false,
      "name": "流程开发应用服务器组",
      "os_type": "windows",
      "primary_server_group_ids": [
        "string"
      ],
      "product_id": "workspace.x86.general.xlarge2",
      "secondary_server_group_ids": [
        "string"
      ],
      "server_group_status": false,
      "site_id": "ae985216-83fa-46b6-ab03-a36dcb3dd05a",
      "site_type": "CENTER",
      "storage_mount_policy": "ANY",
      "subnet_id": "0ddf778f-c0fe-4717-9251-001caee7c95e",
      "system_disk_size": 10,
      "system_disk_type": "SSD",
      "update_time": "2022-03-07T10:40:43.858Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
