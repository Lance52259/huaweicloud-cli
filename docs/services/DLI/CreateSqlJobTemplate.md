# CreateSqlJobTemplate

该API用于存储指定的SQL语句，后续可以重复使用。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/sqls`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --sql
    required    string    body    新增的SQL模板。
  --sql_name
    required    string    body    新增SQL模板名称，该名称在当前工程下必须唯一。
  --description
    optional    string    body    新增SQL模板的描述信息，可以为空字符串。
  --group
    optional    string    body    分组名称。
```

## 请求示例

1. 执行 `hcloud DLI CreateSqlJobTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateSqlJobTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "group": "value",
    "sql": "value",
    "sql_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI CreateSqlJobTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group
    string    SQL模板分组名称。
  is_success
    boolean    是否成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。执行失败时，用于显示执行失败的原因。
  sql_id
    string    新增SQL模板的ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group": "string",
  "is_success": true,
  "message": "string",
  "sql_id": "string"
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
