# ListSqlJobDefendRules

该API用于批量获取SQL拦截规则。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sql-defend-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    分页个数。
  --offset
    optional    integer    query    分页偏移量。
  --queue_name
    optional    string    query    队列名称。
  --rule_name
    optional    string    query    规则名称。
```

## 请求示例

1. 执行 `hcloud DLI ListSqlJobDefendRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListSqlJobDefendRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "queue_name": "value",
    "rule_name": "value"
  }
}
```

```bash
hcloud DLI ListSqlJobDefendRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  rules
    array    用户自定义规则信息。
  rules.category
    string    规则状态类型
  rules.create_time
    integer    创建时间
  rules.desc
    string    用户规则描述
  rules.engine_rules
    object    规则详情
  rules.project_id
    string    项目编号
  rules.queue_names
    array    队列名称
  rules.rule_id
    string    规则类型
  rules.rule_name
    string    规则名称
  rules.rule_uuid
    string    规则唯一标识
  rules.sys_desc
    string    系统规则描述
  rules.update_time
    integer    更新时间
  total_count
    integer    总个数。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "rules": [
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
  ],
  "total_count": 0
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
