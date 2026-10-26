# ShowSecurityNoMaskingTableResult

This API is used to query the tables for which no static masking task has been performed.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/diagnose/masking-result`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --diagnose_id
    required    string    query    Diagnosis task ID, which can be obtained through the diagnosis result API of the data permission control module
  --cluster_name
    optional    string    query    cluster name
  --database
    optional    string    query    Database name
  --datasource_type
    optional    string    query    datasource type,HIVE
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowSecurityNoMaskingTableResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowSecurityNoMaskingTableResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "database": "value",
    "datasource_type": "value",
    "diagnose_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowSecurityNoMaskingTableResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of tables
  tables.[N].id
    string    UUID
  tables.[N].project_id
    string    Project ID
  tables.[N].task_id
    string    Diagnosis task ID
  tables.[N].datasource_type
    string    Data source type
  tables.[N].cluster_name
    string    Cluster name
  tables.[N].database
    string    Database name
  tables.[N].schema
    string    Schema name
  tables.[N].table
    string    Table name
  tables.[N].remark
    string    Remarks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tables": [
    {
      "cluster_name": "dws",
      "database": "test1",
      "datasource_type": "DWS",
      "id": "02520cbff97c58ed963844bf5590bded",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "remark": "remark",
      "schema": "public",
      "table": "table",
      "task_id": "eb0e436378924a05878029e0b153a257"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
