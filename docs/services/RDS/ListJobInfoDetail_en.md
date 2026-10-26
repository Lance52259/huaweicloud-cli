# ListJobInfoDetail

This API is used to obtain the task information of a specified Microsoft SQL Server DB instance within a specified time range.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/tasklist/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --start_time
    required    string    query    Start time in the UTC timestamp format
  --end_time
    optional    string    query    End time in the UTC timestamp format
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListJobInfoDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListJobInfoDetail --skeleton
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
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListJobInfoDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job": {
    "created": "2020-07-15T08:46:10+0000",
    "ended": "2020-07-15T08:50:29+0000",
    "id": "d161864e-7f64-49ac-81d1-bf91a4eee31b",
    "instance": {
      "id": "dc85f4750ff6422ab8e3d30c638804c8in04",
      "name": "rds-8d43-0003"
    },
    "name": "BackupSnapshotSqlserverInInstance",
    "process": "",
    "status": "Completed",
    "task_detail": {
      "\\\"description\\\":\\\"Manually back up instance 3rds-8d43-0003\\\"": null,
      "\\\"instanceId\\\":\\\"dc85f4750ff6422ab8e3d30c638804c8in04\\\"": null,
      "\\\"name\\\":\\\"backup-7641\\\"": null
    }
  }
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
