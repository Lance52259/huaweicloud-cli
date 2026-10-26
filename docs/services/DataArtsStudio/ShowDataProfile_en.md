# ShowDataProfile

get data profile

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v3/{{project_id}}/asset/profile`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --database_name
    required    string    query    database name
  --db_type
    required    string    query    database type
  --dw_id
    required    string    query    Data connection ID
  --table_name
    required    string    query    table name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowDataProfile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowDataProfile --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "db_type": "value",
    "dw_id": "value",
    "table_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowDataProfile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.db_type
    string    db_type
  data.cancel
    boolean    cancel
  data.table_size
    number    table size
  data.database_name
    string    database name
  data.obs_common_config
    string    obs common config
  data.total_row_count
    string    total row count
  data.fields_name.[N]
    array<string>    fields name
  data.table_name
    string    table name
  data.sample
    string    sample
  data.update_date
    string    update date
  data.row_count
    number    row count
  data.column_count
    number    column count
  data.unique
    boolean    unique
  data.auto_stop
    boolean    auto stop
  data.time_profile
    boolean    time profile
  data.queue
    string    duilie
  data.dw_id
    string    dw_id
  data.colunms_metric
    object    colunms metric
  data.columns_list.[N].column_name
    string    column name
  data.columns_list.[N].description
    string    description
  data.columns_list.[N].type
    string    type
  rowkey
    string    rowkey
  status
    string    status
```

## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
