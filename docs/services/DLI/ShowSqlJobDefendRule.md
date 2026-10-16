# ShowSqlJobDefendRule

该API用于获取单个SQL拦截规则。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sql-defend-rules/{{rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --rule_id
    required    string    path    拦截规则唯一标识。
```

## 请求示例

```bash
hcloud DLI ShowSqlJobDefendRule --cli-profile=profileName --project_id=value --rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  category
    string    规则状态类型
  create_time
    integer    创建时间
  desc
    string    用户规则描述
  engine_rules
    object    规则详情
  project_id
    string    项目编号
  queue_names
    array    队列名称
  rule_id
    string    规则类型
  rule_name
    string    规则名称
  rule_uuid
    string    规则唯一标识
  sys_desc
    string    系统规则描述
  update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "category": "static",
  "create_time": 0,
  "desc": "string",
  "engine_rules": {
    "hint": 10
  },
  "project_id": "ee4003c5-86ab-45b7-a3f3-681268b45c6c",
  "queue_names": [
    "string"
  ],
  "rule_id": "static_0001",
  "rule_name": "bigdata_queue",
  "rule_uuid": "ee4003c5-86ab-45b7-a3f3-681268b45c6c",
  "sys_desc": "string",
  "update_time": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
