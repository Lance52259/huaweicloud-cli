# CreateLineageInfo

创建血缘信息

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/lineage/lineage-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio CreateLineageInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateLineageInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cluster_id": "string",
    "connection_id": "string",
    "connection_name": "string",
    "data_source_type": "string",
    "job_id": "string",
    "node_name": "string",
    "table_lineage": {
      "column_lineages": [
        {
          "input_columns": [
            {
              "column": "string",
              "database": "string",
              "schema": "string",
              "table": "string"
            }
          ],
          "output_columns": [
            {
              "column": "string",
              "database": "string",
              "schema": "string",
              "table": "string"
            }
          ]
        }
      ],
      "input_tables": [
        {
          "catalog": "string",
          "database": "string",
          "schema": "string",
          "table": "string"
        }
      ],
      "output_tables": [
        {
          "catalog": "string",
          "database": "string",
          "schema": "string",
          "table": "string"
        }
      ]
    },
    "workspace_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio CreateLineageInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
