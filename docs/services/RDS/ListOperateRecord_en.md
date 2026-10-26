# ListOperateRecord

Query operation records of a specified instance

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/operate-record`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_time
    required    integer    body    Query end time, in millisecond timestamp format.
  --start_time
    required    integer    body    Query start time, in millisecond timestamp format.
  --level
    optional    string    body    Event level
  --limit
    optional    string    body    Query limit, default is 10.
  --offset
    optional    string    body    Query offset, default is 0.
  --operate_type
    optional    string    body    Operation type
  --order
    optional    string    body    Sort order, default is desc (descending). Options: desc (descending), asc (ascending).
  --sort
    optional    string    body    Sort field, default is operate_time. Options: operate_type, user_name, operate_time, level.
  --user_name
    optional    string    body    Username
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListOperateRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListOperateRecord --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": 1,
    "level": "value",
    "limit": "value",
    "offset": "value",
    "operate_type": "value",
    "order": "value",
    "sort": "value",
    "start_time": 1,
    "user_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListOperateRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  all_operate_type
    array    All event types
  count
    integer    Total number of event records returned by this query
  traces
    array    Event records returned by this query
  traces.level
    string    Event level
  traces.operate_time
    integer    Operation time
  traces.operate_type
    string    Operation type
  traces.user_name
    string    Username
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "all_operate_type": [
    "string"
  ],
  "count": 0,
  "traces": [
    {
      "level": "string",
      "operate_time": 0,
      "operate_type": "string",
      "user_name": "string"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
