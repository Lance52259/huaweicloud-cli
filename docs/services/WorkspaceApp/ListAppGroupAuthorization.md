# ListAppGroupAuthorization

查询应用内已授权的用户列表。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-groups/actions/list-authorizations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --account
    optional    string    query    应用授权的用户(组)名称，精确查询。
  --account_id
    optional    string    query    应用授权的用户(组)ID，精确查询。
  --account_type
    optional    string    query    应用授权的用户(组)类型：
    * 'USER' - 用户
    * 'USER_GROUP' - 用户组
  --app_group_id
    optional    string    query    应用组ID。
  --limit
    optional    integer    query    单次查询的大小[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListAppGroupAuthorization --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListAppGroupAuthorization --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "account": "value",
    "account_id": "value",
    "account_type": "value",
    "app_group_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud WorkspaceApp ListAppGroupAuthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  authorizations.[N].id
    string    授权ID。
  authorizations.[N].account_id
    string    用户ID(或用户组ID)。
  authorizations.[N].account
    string    用户名(或用户组名)。
  authorizations.[N].app_id
    string    应用ID (按照组授权时,该字段为空)。
  authorizations.[N].app_name
    string    应用名称 (按照组授权时,该字段为空)。
  authorizations.[N].app_group_id
    string    应用组ID。
  authorizations.[N].app_group_name
    string    应用组名称。
  authorizations.[N].authorization_type
    string    授权类型，基于应用(组)授权，默认为APP_GROUP授权。
    * `APP` - 按照应用授权（***尚未支持***）。
    * `APP_GROUP` - 按照应用组授权。
  authorizations.[N].account_type
    string    用户类型：
    * `USER` - 用户
    * `USER_GROUP` - 用户组
  authorizations.[N].platform_type
    string    平台类型：
    * `AD` - AD域
    * `LOCAL` - LiteAs
    * `SYSTEM` - 系统内置
  authorizations.[N].domain
    string    域名称。
  authorizations.[N].create_at
    string    发布时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authorizations": [
    {
      "account": "user000",
      "account_type": "USER",
      "app_group_id": "575772274859184146",
      "app_group_name": "开放性API创建应用组测试",
      "app_id": "",
      "app_name": "",
      "authorization_type": "APP_GROUP",
      "create_at": "2023-06-06T14:14:05.576Z",
      "domain": "wksapp***.huawei.com"
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
