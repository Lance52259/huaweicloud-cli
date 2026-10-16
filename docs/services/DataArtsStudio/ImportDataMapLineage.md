# ImportDataMapLineage

血缘导入接口，一次性获取所有作业算子的血缘。该接口功能处于邀测阶段，后续将随功能公测将逐步开放。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/datamap/lineage/import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    required    string    header    实例ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --input_source_id
    required    string    body    上游血缘sourceId。
  --lineage_configs.[N].name
    required    string    body    节点名称。
  --output_source_id
    required    string    body    下游血缘sourceId。
  --lineage_configs.[N].column_lineages.[N].input_columns.[N].column
    optional    string    body    字段名称。
  --lineage_configs.[N].column_lineages.[N].input_columns.[N].database
    optional    string    body    数据库名称。
  --lineage_configs.[N].column_lineages.[N].input_columns.[N].is_exist
    optional    boolean    body    是否存在。
  --lineage_configs.[N].column_lineages.[N].input_columns.[N].schema
    optional    string    body    schema名称。
  --lineage_configs.[N].column_lineages.[N].input_columns.[N].table
    optional    string    body    表名称。
  --lineage_configs.[N].column_lineages.[N].name
    optional    string    body    字段血缘节点名称。
  --lineage_configs.[N].column_lineages.[N].output_column.column
    optional    string    body    字段名称。
  --lineage_configs.[N].column_lineages.[N].output_column.database
    optional    string    body    数据库名称。
  --lineage_configs.[N].column_lineages.[N].output_column.is_exist
    optional    boolean    body    是否存在。
  --lineage_configs.[N].column_lineages.[N].output_column.schema
    optional    string    body    schema名称。
  --lineage_configs.[N].column_lineages.[N].output_column.table
    optional    string    body    表名称。
  --lineage_configs.[N].input_tables.[N].database
    optional    string    body    数据库名称。
  --lineage_configs.[N].input_tables.[N].is_exist
    optional    boolean    body    是否存在。
  --lineage_configs.[N].input_tables.[N].schema
    optional    string    body    schema名称。
  --lineage_configs.[N].input_tables.[N].table
    optional    string    body    表名称。
  --lineage_configs.[N].output_table.database
    optional    string    body    数据库名称。
  --lineage_configs.[N].output_table.is_exist
    optional    boolean    body    是否存在。
  --lineage_configs.[N].output_table.schema
    optional    string    body    schema名称。
  --lineage_configs.[N].output_table.table
    optional    string    body    表名称。
  --lineage_configs.[N].sql_statement
    optional    string    body    待接续sql语句。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ImportDataMapLineage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ImportDataMapLineage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "input_source_id": "value",
    "lineage_configs": [
      {
        "column_lineages": [
          {
            "input_columns": [
              {
                "column": "value",
                "database": "value",
                "is_exist": true,
                "schema": "value",
                "table": "value"
              }
            ],
            "name": "value",
            "output_column": {
              "column": "value",
              "database": "value",
              "is_exist": true,
              "schema": "value",
              "table": "value"
            }
          }
        ],
        "input_tables": [
          {
            "database": "value",
            "is_exist": true,
            "schema": "value",
            "table": "value"
          }
        ],
        "name": "value",
        "output_table": {
          "database": "value",
          "is_exist": true,
          "schema": "value",
          "table": "value"
        },
        "sql_statement": "value"
      }
    ],
    "output_source_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ImportDataMapLineage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  guids.[N].node
    string    节点guid。
  guids.[N].column_lineages.[N]
    array<string>    schema名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "guids": [
    {
      "column_lineages": [
        "dd10a433e2199f8fc5f38285394c3ac4"
      ],
      "node": "285cde264c25d20e030e5f7822097c22"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
