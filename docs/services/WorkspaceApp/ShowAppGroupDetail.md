# ShowAppGroupDetail

查询应用组详情。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-groups/{{app_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_group_id
    required    string    path    应用组ID。
```

## 请求示例

```bash
hcloud WorkspaceApp ShowAppGroupDetail --cli-profile=profileName --project_id=value --app_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    应用组ID。
  name
    string    应用组名称。
  app_server_group_id
    string    应用服务器组ID。
  app_server_group_name
    string    应用服务器组名称。
  description
    string    应用组描述。
  authorization_type
    string    授权类型，基于应用(组)授权，默认为APP_GROUP授权。
    * `APP` - 按照应用授权（***尚未支持***）。
    * `APP_GROUP` - 按照应用组授权。
  tenant_id
    string    租户ID。
  app_type
    string    服务器组应用类型：
    * `SESSION_DESKTOP_APP` - 会话桌面app
    * `COMMON_APP` - 普通app
  create_at
    string    发布时间。
  app_count
    integer    应用数量。
  app_server_group_name
    string    应用服务器组名称。
  app_server_group_description
    string    应用组描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_count": 10,
  "app_server_group_description": "应用服务器组XXXXX",
  "app_server_group_id": "1",
  "app_server_group_name": "XXX应用服务器组",
  "app_type": "SESSION_DESKTOP_APP",
  "authorization_type": "APP_GROUP",
  "create_at": "2022-03-07T10:40:43.858Z",
  "description": "XXX公司 软件开发应用组。",
  "id": "1",
  "name": "流程开发应用组",
  "tenant_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
