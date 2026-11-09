# ShowHtapErrorLogDetail

This API is used to query error logs of the kernel.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/starrocks/error-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Standard HTAP instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in17**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --end_time
    required    string    body    **Definition**
    End time of the log. The format is yyyy-mm-ddThh:mm:ssZ.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    N/A
  --level
    required    string    body    **Definition**
    Log level.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Range**
    N/A
  --limit
    required    string    body    **Definition**
    Number of records to be queried.
    
    **Constraints**
    
    N/A
    
    **Range**
    0–100
    
    **Default Value**
    N/A
  --node_id
    required    string    body    **Definition**
    ID of a standard HTAP instance node.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    N/A
  --start_time
    required    string    body    **Definition**
    Start time of the log. The format is yyyy-mm-ddThh:mm:ssZ.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Range**
    N/A
  --line_num
    optional    string    body    **Definition**
    Sequence number of the final log in the last query result. This parameter is not required for the first query, but is required for subsequent pagination queries.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowHtapErrorLogDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowHtapErrorLogDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "2025-05-12T02:14:27+0100",
    "level": "WARNING",
    "limit": 10,
    "line_num": 1669344916000,
    "node_id": "aeb9e81135b34197bab8636fc8a1c569no17",
    "start_time": "2025-05-12T00:14:27+0100"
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
hcloud GaussDB ShowHtapErrorLogDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_log_list.[N].node_id
    string    **Definition**
    ID of a standard HTAP instance node.
    
    **Range**
    
    N/A
  error_log_list.[N].time
    string    **Definition**
    Log time.
    
    **Range**
    
    N/A
  error_log_list.[N].level
    string    **Definition**
    Log level.
    
    **Range**
    
    N/A
  error_log_list.[N].content
    string    **Definition**
    Log content.
    
    **Range**
    
    N/A
  error_log_list.[N].line_num
    string    **Definition**
    Sequence number of the final log in the last query result. This parameter is not required for the first query, but is required for subsequent pagination queries.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_log_list": [
    {
      "content": "[MY-012091] [InnoDB] Allocated tablespace ID 6 for mysql/node_host_status, old maximum was 4",
      "level": "WARNING",
      "line_num": "1669344916000",
      "node_id": "941d21130b3c4899ad1a752a0945befdno07",
      "time": "2025-04-24T03:25:19"
    }
  ]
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
