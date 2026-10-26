# ListDataMaskStrategies

该API用于批量获取动态脱敏策略。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/data-mask-strategy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ListDataMaskStrategies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListDataMaskStrategies --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ListDataMaskStrategies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
