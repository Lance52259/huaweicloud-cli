# RunSqlConversion

SQL语句转换。

- 云服务：UGO（UGO）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sql-conversion`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --source_db_type
    required    string    body    源数据库类型。
  --sql_statement
    required    string    body    需要转换的SQL语句。
  --target_db_type
    required    string    body    目标数据库类型。其中GaussDB Centralized已弃用。
  --target_db_version
    required    string    body    目标数据库版本。
    （注意：该字段需要与 target_db_type 字段组合成有效的目标数据库类型与版本，当前支持以下组合：
    GaussDB Centralized-2.0（已弃用）；
    GaussDB Primary/Standby-2.0；
    RDS for PostgreSQL-11；
    RDS for PostgreSQL-Enhanced Edition；
    RDS for MySQL-5.7;
    GaussDB(for MySQL) 8.0。)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud UGO RunSqlConversion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UGO RunSqlConversion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "source_db_type": "ORACLE",
    "sql_statement": "string",
    "target_db_type": "RDS for MySQL",
    "target_db_version": 5.7
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud UGO RunSqlConversion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_support_conversion
    boolean    是否支持SQL语句转换。
  converted_sql_statement
    string    转换后的SQL语句。
  unsupported_items.[N].reason
    string    SQL语句不支持转换的原因。
  unsupported_items.[N].suggestion
    string    SQL语句不支持转换的建议。
  unsupported_items.[N].line_number
    integer    行号。
  unsupported_items.[N].position
    integer    位置。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "converted_sql_statement": "create table ugo(col1 NUMERIC(38), col2 VARCHAR);",
  "is_support_conversion": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
