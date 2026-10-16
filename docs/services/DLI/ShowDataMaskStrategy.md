# ShowDataMaskStrategy

该API用于获取单个动态脱敏策略。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/data-mask-strategy/{{strategy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --strategy_id
    required    string    path    拦截规则唯一标识。
```

## 请求示例

```bash
hcloud DLI ShowDataMaskStrategy --cli-profile=profileName --project_id=value --strategy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    integer    创建时间
  database_name
    string    数据库名称。
  name
    string    脱敏策略名称。
  project_id
    string    项目ID。
  rules
    array    列脱敏规则
  rules.column_name
    string    列名。
  rules.create_time
    integer    创建时间。
  rules.rule_id
    string    脱敏规则ID。
  strategy_id
    string    脱敏策略ID。
  table_name
    string    表名称。
  update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 0,
  "database_name": "string",
  "name": "string",
  "project_id": "string",
  "rules": [
    {
      "column_name": "string",
      "create_time": 0,
      "rule_id": "string"
    }
  ],
  "strategy_id": "string",
  "table_name": "string",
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
