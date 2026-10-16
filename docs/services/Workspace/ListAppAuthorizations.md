# ListAppAuthorizations

查询应用授权信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/app-center/apps/{{app_id}}/authorizations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    应用ID。
  --assign_type
    optional    string    query    类型：
    * `ALL_USER` - 所有用户
    * `ASSIGN_USER` - 部分用户
  --limit
    optional    integer    query    单次查询的大小[1-100]，默认值10。
  --name
    optional    string    query    用户名/用户组名。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --target_type
    optional    string    query    类型：
    * `SIMPLE` - 普通用户
    * `USER_GROUP` - 用户组
```

## 请求示例

1. 执行 `hcloud Workspace ListAppAuthorizations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListAppAuthorizations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "app_id": "value",
    "project_id": "value"
  },
  "query": {
    "assign_type": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "target_type": "value"
  }
}
```

```bash
hcloud Workspace ListAppAuthorizations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].account
    string    账户，账户的格式必须为:账户(组)的形式。
  items.[N].domain
    string    域名(用户组必填，不填时使用默认值 local.com)。
  items.[N].account_type
    string    账户类型：
    * 'SIMPLE' - 普通用户
    * 'USER_GROUP' - 用户组
  items.[N].platform_type
    string    平台类型：
    * `AD` - AD域
    * `LOCAL` - LiteAs
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "account": "zhangsan******@test.com",
      "account_type": "SIMPLE",
      "domain": "siv.**.huawei.com",
      "platform_type": "AD"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
