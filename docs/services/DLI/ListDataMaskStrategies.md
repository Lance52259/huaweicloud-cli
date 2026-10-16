# ListDataMaskStrategies

该API用于批量获取动态脱敏策略。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/data-mask-strategy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --database_name
    optional    string    query    数据库名称。
  --limit
    optional    integer    query    分页个数。
  --name
    optional    string    query    策略名称。
  --offset
    optional    integer    query    分页偏移量。
  --table_name
    optional    string    query    表名称。
```

## 请求示例

1. 执行 `hcloud DLI ListDataMaskStrategies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListDataMaskStrategies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "table_name": "value"
  }
}
```

```bash
hcloud DLI ListDataMaskStrategies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  strategies
    array    脱敏策略
  strategies.create_time
    integer    创建时间
  strategies.database_name
    string    数据库名称。
  strategies.name
    string    脱敏策略名称。
  strategies.project_id
    string    项目ID。
  strategies.rules
    array    列脱敏规则
  strategies.rules.column_name
    string    列名。
  strategies.rules.create_time
    integer    创建时间。
  strategies.rules.rule_id
    string    脱敏规则ID。
  strategies.strategy_id
    string    脱敏策略ID。
  strategies.table_name
    string    表名称。
  strategies.update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "strategies": [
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
  ]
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
