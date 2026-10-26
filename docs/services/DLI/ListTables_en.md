# ListTables

This API is used to query information about tables that meet the filtering criteria or all the tables in the specified database.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/databases/{{database_name}}/tables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --database_name
    required    string    path    Name of the database where the table resides.
  --current-page
    optional    integer    query    -
  --keyword
    optional    string    query    Keywords used to filter table names.
  --page-size
    optional    integer    query    -
  --table-type
    optional    string    query    -
  --with-detail
    optional    boolean    query    Whether to obtain detailed information about tables (such as owner and size).
  --with-priv
    optional    boolean    query    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListTables --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "database_name": "value",
    "project_id": "value"
  },
  "query": {
    "current-page": 1,
    "keyword": "value",
    "page-size": 1,
    "table-type": "value",
    "with-detail": true,
    "with-priv": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  table_count
    integer    Total number of tables.
  tables
    array    Table information.
  tables.create_time
    integer    Time when a table is created. The timestamp is in milliseconds.
  tables.current-page
    integer    Current page number. The minimum value is 1.
  tables.data_location
    string    Data storage location, which can be MANAGED, EXTERNAL, or VIEW. EXTERNAL includes the OBS table and CloudTable table.
  tables.data_type
    string    Type of the data to be added to the OBS table. The options are as follows: Parquet, ORC, CSV, JSON, Carbon, and Avro. This parameter is available only in the OBS table.
  tables.last_access_time
    integer    Last update time. The timestamp is in milliseconds.
  tables.location
    string    Storage path on the OBS table.
  tables.owner
    string    Table owner.
  tables.page-size
    integer    Paging size. The minimum value is 1 and the maximum value is 100.
  tables.partition_columns
    array    Partition field. This parameter is valid only for OBS partition tables.
  tables.table_name
    string    Table name.
  tables.table_size
    integer    Size of a DLI table. Set this parameter to **0** for non-DLI tables.
  tables.table_type
    string    Type of a table. Table types include the following:
    EXTERNAL: indicates an OBS table.
    MANAGED: indicates a DLI table.
    VIEW: indicates a view.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "message",
  "table_count": 1,
  "tables": [
    {
      "create_time": 0,
      "current-page": 0,
      "data_location": "OBS",
      "data_type": "csv",
      "last_access_time": 0,
      "location": "s3a://DLI/sqldata/data.txt",
      "owner": "test",
      "page-size": 1,
      "partition_columns": "[\"a0\"]",
      "table_name": "obs_t",
      "table_size": 0,
      "table_type": "EXTERNAL"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
