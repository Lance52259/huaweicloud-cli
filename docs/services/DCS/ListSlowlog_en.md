# ListSlowlog

This API is used to query slow logs.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/slowlog`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --end_time
    required    string    query    Query end time (UTC). Example: **1599494399000**.
  --start_time
    required    string    query    Query start time (UTC). Example: **1598803200000**.
  --limit
    optional    integer    query    Number of records displayed per page.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --role
    optional    string    query    Query node role, The value can be **proxy** or **server**.
  --sort_dir
    optional    string    query    Result sorting order. The value can be **desc** (descending order) or **asc** (ascending order). The default value is **desc**.
  --sort_key
    optional    string    query    Specifies the keyword based on which the return results are sorted. The value can be **start_time** or **duration**. The default value is **start_time**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS ListSlowlog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS ListSlowlog --skeleton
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
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "role": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS ListSlowlog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of records.
  count
    integer    Total number of records.
  slowlogs.[N].id
    integer    Unique ID of a slow log.
  slowlogs.[N].command
    string    Slow command.
  slowlogs.[N].start_time
    string    Execution start time. Example: **2020-06-19T07:06:07Z**.
  slowlogs.[N].duration
    string    Duration, in milliseconds.
  slowlogs.[N].shard_name
    string    Name of the shard where the slow command is executed. This parameter is supported only when the instance type is cluster.
  slowlogs.[N].database_id
    integer    dateBase id
  slowlogs.[N].username
    string    operation user
  slowlogs.[N].node_role
    string    node role
  slowlogs.[N].client_ip
    string    client items ip
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "slowlogs": [
    {
      "command": "SLOWLOG GET 128",
      "database_id": 1,
      "duration": "17",
      "id": 1,
      "shard_name": "group-0",
      "start_time": "2020-06-19T07:06:07Z",
      "username": "default"
    }
  ],
  "total_num": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4800",
  "error_msg": "Invalid start_time in the request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
