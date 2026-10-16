# ShowDataPreview

表数据预览

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/asset/entities/guid/{{guid}}/preview`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --guid
    required    string    path    资产guid，获取方法请参见[数据资产guid](dataartsstudio_02_0351.xml)。
  --data_connection_id
    optional    string    query    连接id
  --data_type
    optional    string    query    数据源表类型，取值范围：hive_table、dws_table、dli_table、dli_table_managed、dli_table_external、dli_table_view、mysql_table、gbase_table、postgre_table、hbase_table、dm_table、doris_table、sqlserver_table。
  --database
    optional    string    query    database名称
  --datasource_workspace_id
    optional    string    query    数据源空间id
  --partitions_condition
    optional    string    query    分区名称，hive类型数据源可使用预览分区中数据
  --schema
    optional    string    query    schema名称
  --table
    optional    string    query    table名称
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowDataPreview --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowDataPreview --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "guid": "value",
    "project_id": "value"
  },
  "query": {
    "data_connection_id": "value",
    "data_type": "value",
    "database": "value",
    "datasource_workspace_id": "value",
    "partitions_condition": "value",
    "schema": "value",
    "table": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowDataPreview --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rows.[N].[N]
    array<object>    表中数据信息
  schema.[N]
    array<object>    字段信息列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rows": null,
  "schema": [
    {
      "name": "string"
    },
    {
      "school": "string"
    },
    {
      "id": "int"
    },
    {
      "address": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
