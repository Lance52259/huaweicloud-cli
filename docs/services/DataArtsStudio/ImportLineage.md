# ImportLineage

血缘查询

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/lineage/import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --[N].column_lineages.[N].input_columns.[N].column
    optional    string    body    字段名称
  --[N].column_lineages.[N].input_columns.[N].database
    optional    string    body    数据库名称
  --[N].column_lineages.[N].input_columns.[N].schema
    optional    string    body    逻辑库名称
  --[N].column_lineages.[N].input_columns.[N].table
    optional    string    body    表名称
  --[N].column_lineages.[N].name
    optional    string    body    作业算子名称
  --[N].column_lineages.[N].output_columns.[N].column
    optional    string    body    字段名称
  --[N].column_lineages.[N].output_columns.[N].database
    optional    string    body    数据库名称
  --[N].column_lineages.[N].output_columns.[N].schema
    optional    string    body    逻辑库名称
  --[N].column_lineages.[N].output_columns.[N].table
    optional    string    body    表名称
  --[N].input_tables.[N].database
    optional    string    body    数据库名称
  --[N].input_tables.[N].schema
    optional    string    body    逻辑库名称
  --[N].input_tables.[N].table
    optional    string    body    表名称
  --[N].name
    optional    string    body    作业算子名称
  --[N].output_tables.[N].database
    optional    string    body    数据库名称
  --[N].output_tables.[N].schema
    optional    string    body    逻辑库名称
  --[N].output_tables.[N].table
    optional    string    body    表名称
  --[N].source_connection_id
    optional    string    body    源数据连接id
  --[N].target_connection_id
    optional    string    body    目标数据连接id
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ImportLineage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ImportLineage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "column_lineages": [
      {
        "input_columns": [
          {
            "column": "value",
            "database": "value",
            "schema": "value",
            "table": "value"
          }
        ],
        "name": "value",
        "output_columns": [
          {
            "column": "value",
            "database": "value",
            "schema": "value",
            "table": "value"
          }
        ]
      }
    ],
    "input_tables": [
      {
        "database": "value",
        "schema": "value",
        "table": "value"
      }
    ],
    "name": "value",
    "output_tables": [
      {
        "database": "value",
        "schema": "value",
        "table": "value"
      }
    ],
    "source_connection_id": "value",
    "target_connection_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ImportLineage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].name
    string    作业算子名称
  [N].type_name
    string    资产类型
  [N].qualified_name
    string    作业资产唯一限定名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "name": "string",
    "qualified_name": "string",
    "type_name": "string"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
