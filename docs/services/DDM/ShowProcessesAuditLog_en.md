# ShowProcessesAuditLog

This API is used to query audit logs of killing sessions.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/processes-audit-log`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID or ID of the associated RDS instance.
  --end_time
    required    string    query    End time in UTC, accurate to milliseconds. The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**. The interval between the start time and the end time must be no more than 7 days.
  --start_time
    required    string    query    Start time in UTC, accurate to milliseconds. The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  --limit
    optional    integer    query    Maximum number of records to be queried.
    
    Value range: 1 to 128 If the parameter value is not specified, 10 is used by default.
  --offset
    optional    integer    query    Index offset. The query starts from the next piece of data indexed by this parameter. The value is 0 by default. The value must be a positive integer.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ShowProcessesAuditLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ShowProcessesAuditLog --skeleton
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
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM ShowProcessesAuditLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  process_audit_logs.[N].execute_time
    string    Time in the UTC format
  process_audit_logs.[N].execute_user_name
    string    Name of the user who executes the task
  process_audit_logs.[N].instance_id
    string    Instance ID
  process_audit_logs.[N].instance_name
    string    Instance name
  process_audit_logs.[N].process_id
    string    Session ID
  total_count
    integer    Total number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "process_audit_logs": [
    {
      "execute_time": "2024-06-18T03:08:15+0800",
      "execute_user_name": "user_name",
      "instance_id": "5af0884170a84164980f79f9f5bf230cin09",
      "instance_name": "UTS-ddm-name",
      "process_id": 6708736
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
