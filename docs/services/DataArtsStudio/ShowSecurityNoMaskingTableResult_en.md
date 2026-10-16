# ShowSecurityNoMaskingTableResult

This API is used to query the tables for which no static masking task has been performed.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/diagnose/masking-result`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DataArtsStudio ShowSecurityNoMaskingTableResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowSecurityNoMaskingTableResult --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud DataArtsStudio ShowSecurityNoMaskingTableResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
