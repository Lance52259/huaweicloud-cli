# UpdateSqlJobTemplate

该API用于更新SQL模板。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/sqls/{{sql_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --sql_id
    required    string    path    -
  --description
    optional    string    body    SQL模板的描述信息，可以为空。
  --group
    optional    string    body    分组名称。
  --sql
    optional    string    body    更新后SQL模板文本。
  --sql_name
    optional    string    body    更新后SQL模板名称，该名称在当前工程下必须唯一。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI UpdateSqlJobTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI UpdateSqlJobTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "group": "string",
    "sql": "string",
    "sql_name": "string"
  },
  "path": {
    "project_id": "value",
    "sql_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI UpdateSqlJobTemplate --cli-profile=profileName --cli-jsonInput=request.json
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
