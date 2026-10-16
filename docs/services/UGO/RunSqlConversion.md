# RunSqlConversion

SQL语句转换。

- 云服务：UGO（UGO）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sql-conversion`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud UGO RunSqlConversion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UGO RunSqlConversion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "source_db_type": "value",
    "sql_statement": "value",
    "target_db_type": "value",
    "target_db_version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud UGO RunSqlConversion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
