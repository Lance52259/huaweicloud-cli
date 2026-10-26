# ShowTechnicalAssetsStatistic

This API is used to obtain technical asset statistics.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v3/{{project_id}}/asset/statistic/assets/technical-assets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --limit
    optional    integer    query    pagination parameter, number per page.default all
  --offset
    optional    integer    query    pagination parameter, page number.default all
  --tag
    optional    string    query    Tag name of the technical assets
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowTechnicalAssetsStatistic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowTechnicalAssetsStatistic --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowTechnicalAssetsStatistic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of technical assets
  datasource_statistics.[N].datasource_name
    string    Data connection name
  datasource_statistics.[N].datasource_type
    string    Data connection type
  datasource_statistics.[N].datasource_guid
    string    Data connection GUID
  datasource_statistics.[N].datasource_qualified_name
    string    Name that uniquely identifies the data connection
  datasource_statistics.[N].obs_folder_count
    integer    Number of OBS directories
  datasource_statistics.[N].obs_file_count
    integer    Number of OBS files
  datasource_statistics.[N].css_index_count
    integer    Number of CSS indexes
  datasource_statistics.[N].css_index_field_count
    integer    Number of CSS index fields
  datasource_statistics.[N].namespace_count
    integer    Number of namespaces
  datasource_statistics.[N].ges_vertex_count
    integer    Number of GES vertexes
  datasource_statistics.[N].ges_edge_count
    integer    Number of GES edges
  datasource_statistics.[N].database_count
    integer    Number of databases
  datasource_statistics.[N].stream_count
    integer    Number of streams
  datasource_statistics.[N].table_count
    integer    Number of tables
  datasource_statistics.[N].data_size
    number    Data size
  datasource_statistics.[N].databases.[N].database_name
    string    Database name
  datasource_statistics.[N].databases.[N].database_guid
    string    Database GUID
  datasource_statistics.[N].databases.[N].database_qualified_name
    string    Name that uniquely identifies the database
  datasource_statistics.[N].databases.[N].table_count
    integer    Number of tables in the database
  datasource_statistics.[N].databases.[N].data_size
    number    Data size
  datasource_statistics.[N].folders.[N].folder_name
    string    Folder name
  datasource_statistics.[N].folders.[N].folder_guid
    string    Folder GUID
  datasource_statistics.[N].folders.[N].folder_qualified_name
    string    Name that uniquely identifies the folder
  datasource_statistics.[N].folders.[N].object_count
    integer    Number of objects
  datasource_statistics.[N].folders.[N].data_size
    number    Data size
  datasource_statistics.[N].css_indices.[N].index_name
    string    Index name
  datasource_statistics.[N].css_indices.[N].index_guid
    string    Index GUID
  datasource_statistics.[N].css_indices.[N].index_qualified_name
    string    Name that uniquely identifies the index
  datasource_statistics.[N].css_indices.[N].index_doc_count
    integer    Number of documents in the index
  datasource_statistics.[N].css_indices.[N].index_data_size
    number    Index data size
  datasource_statistics.[N].namespaces.[N].namespace_name
    string    Namespace name
  datasource_statistics.[N].namespaces.[N].namespace_guid
    string    Namespace GUID
  datasource_statistics.[N].namespaces.[N].namespace_qualified_name
    string    Name that uniquely identifies the namespace
  datasource_statistics.[N].namespaces.[N].table_count
    integer    Number of tables in the namespace
  datasource_statistics.[N].dis_streams.[N].stream_name
    string    Stream name
  datasource_statistics.[N].dis_streams.[N].stream_guid
    string    Stream GUID
  datasource_statistics.[N].dis_streams.[N].stream_qualified_name
    string    Name that uniquely identifies the stream
  datasource_statistics.[N].dis_streams.[N].partition_count
    integer    Number of partitions
  datasource_statistics.[N].dis_streams.[N].app_count
    integer    Number of DIS apps
  datasource_statistics.[N].dis_streams.[N].task_count
    integer    Number of dump tasks
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
