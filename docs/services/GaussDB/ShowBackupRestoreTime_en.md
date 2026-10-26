# ShowBackupRestoreTime

This API is used to query the recovery time period of a DB instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/restore-time`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID of a tenant in a project.
  --date
    optional    string    query    **Definition**
    
    Date to be queried.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value is in the yyyy-mm-dd format, and the time zone is UTC.
    
    **Default Value**
    
    N/A
  --end_time
    optional    string    query    **Definition**
    
    Timestamp when the query ends.
    
    **Constraints**
    
    - If **end_time** is specified, **start_time** is mandatory.
    - If **date** is specified, **end_time** becomes invalid.
    
    **Range**
    
    The value is a Unix timestamp in milliseconds and represents UTC time. When specifying the parameter, convert the local time from your relevant time zone to a UTC timestamp first. For example, for a time in the Beijing time zone (UTC+08:00), subtract 8 hours to get the UTC timestamp.
    
    **Default Value**
    
    N/A
  --start_time
    optional    string    query    **Definition**
    
    Timestamp when the query starts.
    
    **Constraints**
    
    - If **start_time** is specified, **end_time** is mandatory.
    - If **date** is specified, **start_time** becomes invalid.
    
    **Range**
    
    The value is a Unix timestamp in milliseconds and represents UTC time. When specifying the parameter, convert the local time from your relevant time zone to a UTC timestamp first. For example, for a time in the Beijing time zone (UTC+08:00), subtract 8 hours to get the UTC timestamp.
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowBackupRestoreTime --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowBackupRestoreTime --skeleton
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
    "date": "value",
    "end_time": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowBackupRestoreTime --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  restore_times.[N].start_time
    integer    Start time of the restoration time range in the UNIX timestamp format. The unit is millisecond and the time zone is UTC.
  restore_times.[N].end_time
    integer    End time of the restoration time range in the UNIX timestamp format. The unit is millisecond and the time zone is UTC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "restore_times": [
    {
      "end_time": 1675094400000,
      "start_time": 1675149246000
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
