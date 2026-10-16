# ShowTechnicalAssetsStatistic

获取技术资产统计信息

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/asset/statistic/assets/technical-assets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --limit
    optional    integer    query    分页参数，每页数量，默认查询所有
  --offset
    optional    integer    query    分页参数，查询偏移量，默认查询所有
  --tag
    optional    string    query    标签名，指定标签名称可以获取此标签对应技术资产的统计信息。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowTechnicalAssetsStatistic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowTechnicalAssetsStatistic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "tag": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowTechnicalAssetsStatistic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数据连接总数
  datasource_statistics.[N].datasource_name
    string    数据连接名称
  datasource_statistics.[N].datasource_type
    string    数据连接类型
  datasource_statistics.[N].datasource_guid
    string    数据连接guid
  datasource_statistics.[N].datasource_qualified_name
    string    数据连接唯一标识名称
  datasource_statistics.[N].obs_folder_count
    integer    obs目录数
  datasource_statistics.[N].obs_file_count
    integer    obs文件数
  datasource_statistics.[N].css_index_count
    integer    css索引数
  datasource_statistics.[N].css_index_field_count
    integer    css 索引字段数目
  datasource_statistics.[N].namespace_count
    integer    命名空间数
  datasource_statistics.[N].ges_vertex_count
    integer    ges点的总数
  datasource_statistics.[N].ges_edge_count
    integer    ges边的总数
  datasource_statistics.[N].database_count
    integer    数据库总数
  datasource_statistics.[N].stream_count
    integer    通道总数
  datasource_statistics.[N].table_count
    integer    表总数
  datasource_statistics.[N].data_size
    number    数据大小
  datasource_statistics.[N].databases.[N].database_name
    string    数据库名称
  datasource_statistics.[N].databases.[N].database_guid
    string    数据库guid
  datasource_statistics.[N].databases.[N].database_qualified_name
    string    数据库的唯一标识名称
  datasource_statistics.[N].databases.[N].table_count
    integer    数据库中表数目
  datasource_statistics.[N].databases.[N].data_size
    number    数据量大小
  datasource_statistics.[N].folders.[N].folder_name
    string    目录名称
  datasource_statistics.[N].folders.[N].folder_guid
    string    目录的guid
  datasource_statistics.[N].folders.[N].folder_qualified_name
    string    目录的唯一标识名称
  datasource_statistics.[N].folders.[N].object_count
    integer    对象总数
  datasource_statistics.[N].folders.[N].data_size
    number    数据量
  datasource_statistics.[N].css_indices.[N].index_name
    string    索引名称
  datasource_statistics.[N].css_indices.[N].index_guid
    string    索引的guid
  datasource_statistics.[N].css_indices.[N].index_qualified_name
    string    索引的唯一标识名称
  datasource_statistics.[N].css_indices.[N].index_doc_count
    integer    索引中文档总数
  datasource_statistics.[N].css_indices.[N].index_data_size
    number    索引数据量大小
  datasource_statistics.[N].namespaces.[N].namespace_name
    string    命名空间的名称
  datasource_statistics.[N].namespaces.[N].namespace_guid
    string    命名空间的guid
  datasource_statistics.[N].namespaces.[N].namespace_qualified_name
    string    命名空间的唯一标识名称
  datasource_statistics.[N].namespaces.[N].table_count
    integer    命名空间下的表总数
  datasource_statistics.[N].dis_streams.[N].stream_name
    string    通道名称
  datasource_statistics.[N].dis_streams.[N].stream_guid
    string    通道GUID
  datasource_statistics.[N].dis_streams.[N].stream_qualified_name
    string    通道的唯一标识名称
  datasource_statistics.[N].dis_streams.[N].partition_count
    integer    分区数
  datasource_statistics.[N].dis_streams.[N].app_count
    integer    dis的app数目
  datasource_statistics.[N].dis_streams.[N].task_count
    integer    转储任务数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "datasource_statistics": [
    {
      "css_index_count": 0,
      "css_index_field_count": 0,
      "css_indices": null,
      "data_size": 5478,
      "database_count": 1,
      "databases": [
        {
          "data_size": 5478,
          "database_guid": "e2b12c35-48ee-441f-a357-e338a85f5d00",
          "database_name": "cbu_training",
          "database_qualified_name": "cbu_training@dli.0833a5737480d53b2f25c010dc1a7b88-workspace-61aa10df45e54431a1901cb3527adab8",
          "table_count": 1
        }
      ],
      "datasource_guid": "0fff4057-c206-4dc3-a4ac-73ffc332bc9a",
      "datasource_name": "dli",
      "datasource_qualified_name": "dli@0833a5737480d53b2f25c010dc1a7b88-workspace-61aa10df45e54431a1901cb3527adab8",
      "datasource_type": "dli",
      "dis_streams": null,
      "folders": null,
      "ges_edge_count": 0,
      "ges_vertex_count": 0,
      "namespace_count": 0,
      "namespaces": null,
      "obs_file_count": 0,
      "obs_folder_count": 0,
      "stream_count": 0,
      "table_count": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
