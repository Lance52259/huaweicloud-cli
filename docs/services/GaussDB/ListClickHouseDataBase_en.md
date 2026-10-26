# ListClickHouseDataBase

This API is used to query databases.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/databases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    ClickHouse instance ID, which is compliant with the UUID format.
  --database_name
    optional    string    query    Database name.
  --limit
    optional    integer    query    Number of records to be queried. The default value is **10**. The value must be a positive integer ranging from 1 to 100.
  --offset
    optional    integer    query    Index offset. The default value is **0**. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. If the value is set to **0**, indicating that the query starts from the first piece of data. The value must be a number but cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListClickHouseDataBase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListClickHouseDataBase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListClickHouseDataBase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  databases.[N]
    array<string>    Database list.
  total_count
    integer    Total number of databases.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"databases\": [\n        \"black_0003_47852503\",\n        \"blackwhite_0017_22525694\",\n        \"blackwhite_0022_05703881\",\n        \"blackwhite_0022_74636728\",\n        \"db_par_00473111\",\n        \"db_par_06456394\",\n        \"db_par_09021212\",\n        \"db_par_12417082\",\n        \"db_par_14323386\",\n        \"db_par_19408230\"\n    ],\n    \"total_count\": 42,\n}"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
