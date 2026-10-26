# CreateLogDumpObs

This API is used to dump logs of one or more specified log streams to OBS.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/log-dump/obs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_group_id
    required    string    body    Log group ID.
  --log_stream_ids.[N]
    required    array<string>    body    Indicates the log stream ID list. You can specify one or more log streams for periodic OBS dump.
  --obs_bucket_name
    required    string    body    OBS bucket name.
  --period
    required    integer    body    Length of the dump period. The value of this parameter must be ["2min","5min","30min","1hour","3hour","6hour","12hour"] in the list after being combined with period_unit.
  --period_unit
    required    string    body    Unit of the dump period. The value of this parameter must be ["2min","5min","30min","1hour","3hour","6hour","12hour"] in the list after being combined with the value of period.
  --storage_format
    required    string    body    Dump format RAW/JSON. The default value is RAW.
  --type
    required    string    body    Periodic dump. This parameter must be set to cycle.
  --dir_prefix_name
    optional    string    body    User-defined folder path.
  --prefix_name
    optional    string    body    Prefix of the log file dumped to the OBS bucket.
  --switch_on
    optional    boolean    body    Indicates whether to enable dumping. The value is true or false. The default value is true.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS CreateLogDumpObs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateLogDumpObs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dir_prefix_name": "value",
    "log_group_id": "value",
    "log_stream_ids": [
      {}
    ],
    "obs_bucket_name": "value",
    "period": 1,
    "period_unit": "value",
    "prefix_name": "value",
    "storage_format": "value",
    "switch_on": true,
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS CreateLogDumpObs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  log_dump_obs_id
    string    Dump ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "log_dump_obs_id": "45fdc36b-xxxx-4567-xxxx-559xxxxdf968"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.0009",
  "error_msg": "Failed to validate the request body"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "LTS.0414",
  "error_msg": "Invalid token"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "LTS.0001",
  "error_msg": "Invalid projectId"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0202",
  "error_msg": "Failed to query lts struct log"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
