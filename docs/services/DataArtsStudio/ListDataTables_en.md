# ListDataTables

This API is used to obtain tables in the data source.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/{{connection_id}}/datatables`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Data connection ID
  --database_name
    required    string    query    Database name
  --limit
    optional    string    query    Maximum number of data records
  --offset
    optional    string    query    Offset
  --table_name
    optional    string    query    Names of the tables to be queried
```

## Examples

1. Run `hcloud DataArtsStudio ListDataTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListDataTables --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "limit": "value",
    "offset": "value",
    "table_name": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListDataTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Number of tables in the current database
  tables.[N].table_name
    string    Table name
  tables.[N].table_id
    string    Table ID
  tables.[N].table_name_cn
    string    Table name in Chinese
  tables.[N].columns
    string    Table fields
  tables.[N].dw_id
    string    Data connection ID
  tables.[N].dw_name
    string    Data connection name
  tables.[N].dw_type
    string    Data connection type
  tables.[N].database_name
    string    Database name
  tables.[N].schema_name
    string    Schema name
  tables.[N].life_cycle
    integer    Table lifecycle
  tables.[N].description
    string    Table description
  tables.[N].user_id
    string    User ID
  tables.[N].user_name
    string    Username
  tables.[N].project_id
    string    Project ID
  tables.[N].create_time
    string    Table creation time
  tables.[N].table_size
    integer    Table size
  tables.[N].total_count
    integer    Total number of tables obtained from the current search criteria
  tables.[N].is_valid
    integer    Whether the table is valid
  tables.[N].extra_setting
    string    Additional table settings
  tables.[N].partitioned
    boolean    Whether to partition data
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tables": [
    {
      "columns": null,
      "create_time": null,
      "database_name": "postgres",
      "description": null,
      "dw_id": "9b18c0ad6ef5404caef4e6cbaccdae6f",
      "dw_name": "dws_xiaoyu",
      "dw_type": "DWS",
      "extra_setting": null,
      "is_valid": 1,
      "life_cycle": 0,
      "partitioned": true,
      "project_id": null,
      "schema_name": "dm_autotest",
      "table_id": "NativeTable-9b18c0ad6ef5404caef4e6cbaccdae6f-postgres-dm_autotest-kuaallfuhe01",
      "table_name": "kuaallfuhe01",
      "table_name_cn": null,
      "table_size": 0,
      "total_count": 15,
      "user_id": "ei_dayu_y00321344_01",
      "user_name": null
    }
  ],
  "total_count": 15
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
