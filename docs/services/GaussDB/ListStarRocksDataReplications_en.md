# ListStarRocksDataReplications

This API is used to query data synchronization tasks of a StarRocks instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/databases/replication`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    StarRocks instance ID, which is compliant with the UUID format.
  --limit
    optional    string    query    Number of records to be queried. Number of data synchronization tasks displayed on each page.
  --offset
    optional    string    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListStarRocksDataReplications --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListStarRocksDataReplications --skeleton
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
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListStarRocksDataReplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    string    Total number of data synchronization tasks.
  replications.[N].source_database
    string    TaurusDB database.
  replications.[N].target_database
    string    Destination database.
  replications.[N].task_name
    string    Synchronization task name.
  replications.[N].status
    string    Current status. **Yes**: normal; **No**: abnormal.
  replications.[N].stage
    string    Synchronization stage. **wait**: synchronization pending; **incremental**: incremental synchronization; **full**: full synchronization; **cancelled**: synchronization cancelled; **paused**: synchronization paused.
  replications.[N].percentage
    string    Progress, in percentage.
  replications.[N].catchup_stage
    string    Catchup stage. **wait**: synchronization pending; **incremental**: incremental synchronization; **full**: full synchronization; **cancelled**: synchronization cancelled; **paused**: synchronization paused.
  replications.[N].catchup_percentage
    string    Catchup progress percentage.
  ext_text
    string    Extended field.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ext_text": null,
  "replications": [
    {
      "catchup_percentage": 0,
      "catchup_stage": null,
      "percentage": 100,
      "source_database": "source_database",
      "stage": "Incremental",
      "status": "Yes",
      "target_database": "target_database",
      "task_name": "task_name"
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "Instance not found."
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
