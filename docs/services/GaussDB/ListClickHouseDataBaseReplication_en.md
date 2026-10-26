# ListClickHouseDataBaseReplication

This API is used to query data synchronization information.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/replication`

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
  --limit
    optional    integer    query    Number of records to be queried. The default value is **10**. The value must be a positive integer ranging from 1 to 100.
  --offset
    optional    integer    query    Index offset. The default value is **0**. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. If the value is set to **0**, indicating that the query starts from the first piece of data. The value must be a number but cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListClickHouseDataBaseReplication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListClickHouseDataBaseReplication --skeleton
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
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListClickHouseDataBaseReplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of data synchronization tasks.
  replications.[N].source_database
    string    Source database.
  replications.[N].target_database
    string    Destination database.
  replications.[N].status
    string    Current status.
    Value:
    - **normal**
    - **abnormal**
  replications.[N].stage
    string    Synchronization stage.
    Value:
    - **wait**: waiting for synchronization
    - **failed**: synchronization failed
    - **incremental**: incremental synchronization
    - **full**: full synchronization
    - **other**: others
  replications.[N].percentage
    string    Progress, in percentage.
  replications.[N].catchup_stage
    string    Catchup stage.
    Value:
    - **wait**: waiting for synchronization
    - **failed**: synchronization failed
    - **incremental**: incremental synchronization
    - **full**: full synchronization
    - **other**: others
  ext_text
    string    TaurusDB operations, including reboots, specification changes, and switchovers.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ext_text": null,
  "replications": [
    {
      "catchup_stage": null,
      "percentage": 0,
      "source_database": "test",
      "stage": "Full",
      "status": "abnormal",
      "target_database": "test"
    },
    {
      "catchup_stage": null,
      "percentage": 100,
      "stage": "Incremental",
      "status": "normal",
      "target_database": "blackwhite_0018_61474479"
    },
    {
      "catchup_stage": null,
      "percentage": 0,
      "stage": "Wait",
      "status": "normal",
      "target_database": "blackwhite_0017_22525694"
    }
  ],
  "total_count": 3
}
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
