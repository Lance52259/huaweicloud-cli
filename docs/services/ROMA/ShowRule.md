# ShowRule

查询规则详情

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/rules/{{rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --rule_id
    required    string    path    规则ID
```

## 请求示例

```bash
hcloud ROMA ShowRule --cli-profile=profileName --project_id=value --instance_id=value --rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permissions.[N]
    array<string>    权限
  rule_id
    integer    规则ID
  name
    string    规则名称，支持英文大小写，数字，下划线和中划线,长度1-64
  app_id
    string    应用ID
  app_name
    string    应用名称
  description
    string    描述
  status
    integer    规则状态 0-启用 1-停用
  data_parsing_status
    integer    数据解析状态，ENABLE时data_parsing必填 0-启用 1-停用
  sql_field
    string    SQL查询字段
  sql_where
    string    SQL查询条件
  rule_express
    string    完整的规则表达式
  created_user.user_id
    string    用户ID
  created_user.user_name
    string    用户名
  last_updated_user.user_id
    string    用户ID
  last_updated_user.user_name
    string    用户名
  created_datetime
    integer    创建时间，timestamp(ms)，使用UTC时区
  last_updated_datetime
    integer    最后修改时间，timestamp(ms)，使用UTC时区
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "a1503e51-46f7-4d23-8617-7cb2d28dde98",
  "app_name": "app-link",
  "created_datetime": 1607598152997,
  "created_user": {
    "user_id": null,
    "user_name": "user"
  },
  "data_parsing_status": 1,
  "description": null,
  "last_updated_datetime": 1607598152997,
  "last_updated_user": {
    "user_id": null,
    "user_name": "user"
  },
  "name": "rule",
  "permissions": [
    "read",
    "access",
    "delete",
    "modify"
  ],
  "rule_express": null,
  "rule_id": 702244,
  "sql_field": null,
  "sql_where": null,
  "status": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
