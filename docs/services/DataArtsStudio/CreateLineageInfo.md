# CreateLineageInfo

创建血缘信息

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/lineage/lineage-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)
  --cluster_id
    optional    string    body    集群id
  --connection_id
    optional    string    body    数据连接id
  --connection_name
    optional    string    body    数据连接名称
  --data_source_type
    optional    string    body    数据连接类型
  --job_id
    optional    string    body    作业id
  --node_name
    optional    string    body    算子名称
  --table_lineage.column_lineages.[N].input_columns.[N].column
    optional    string    body    字段名称
  --table_lineage.column_lineages.[N].input_columns.[N].database
    optional    string    body    数据库名称
  --table_lineage.column_lineages.[N].input_columns.[N].schema
    optional    string    body    逻辑库名称
  --table_lineage.column_lineages.[N].input_columns.[N].table
    optional    string    body    表名称
  --table_lineage.column_lineages.[N].output_columns.[N].column
    optional    string    body    字段名称
  --table_lineage.column_lineages.[N].output_columns.[N].database
    optional    string    body    数据库名称
  --table_lineage.column_lineages.[N].output_columns.[N].schema
    optional    string    body    逻辑库名称
  --table_lineage.column_lineages.[N].output_columns.[N].table
    optional    string    body    表名称
  --table_lineage.input_tables.[N].catalog
    optional    string    body    目录名称
  --table_lineage.input_tables.[N].database
    optional    string    body    数据库名称
  --table_lineage.input_tables.[N].schema
    optional    string    body    逻辑库名称
  --table_lineage.input_tables.[N].table
    optional    string    body    表名称
  --table_lineage.output_tables.[N].catalog
    optional    string    body    目录名称
  --table_lineage.output_tables.[N].database
    optional    string    body    数据库名称
  --table_lineage.output_tables.[N].schema
    optional    string    body    逻辑库名称
  --table_lineage.output_tables.[N].table
    optional    string    body    表名称
  --workspace_id
    optional    string    body    工作空间id
```

## 请求示例

1. 执行 `hcloud DataArtsStudio CreateLineageInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateLineageInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_id": "value",
    "connection_id": "value",
    "connection_name": "value",
    "data_source_type": "value",
    "job_id": "value",
    "node_name": "value",
    "table_lineage": {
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
          "catalog": "value",
          "database": "value",
          "schema": "value",
          "table": "value"
        }
      ],
      "output_tables": [
        {
          "catalog": "value",
          "database": "value",
          "schema": "value",
          "table": "value"
        }
      ]
    },
    "workspace_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateLineageInfo --cli-profile=profileName --cli-jsonInput=request.json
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
    "name": "test",
    "qualified_name": "manual.a0683065-cfb6-42d3-a0ff-87b2cc5e3c79@node.0833a5737480d53b2f25c010dc1a7b88-workspace-ee119e8faee347a389e8c295b926331c",
    "type_name": "Node"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
