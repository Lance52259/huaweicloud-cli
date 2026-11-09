# UpdateDataMaskStrategy

该API用于更新动态脱敏策略，SQL执行的结果脱敏展示。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/data-mask-strategy/{{strategy_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --strategy_id
    required    string    path    拦截规则唯一标识。
  --database_name
    required    string    body    数据库名称。
  --name
    required    string    body    脱敏策略名称。
  --rules.[N].column_name
    required    string    body    列名。
  --rules.[N].rule_id
    required    string    body    脱敏规则ID。
  --table_name
    required    string    body    表名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI UpdateDataMaskStrategy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI UpdateDataMaskStrategy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "database_name": "string",
    "name": "string",
    "rules": [
      {
        "column_name": "string",
        "rule_id": "string"
      }
    ],
    "table_name": "string"
  },
  "path": {
    "project_id": "value",
    "strategy_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI UpdateDataMaskStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "string"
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
