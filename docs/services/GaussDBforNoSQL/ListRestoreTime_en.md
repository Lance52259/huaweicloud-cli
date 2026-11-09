# ListRestoreTime

This API is used to query the time window when a backup can be restored.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/backups/restorable-time-periods`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID, which can be obtained by following Querying Instances and Details. If there are no instances available, call the API described in Creating an Instance to create one.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --end_time
    optional    string    query    **Definition**
    End time point that the backup can be restored to. The time point is in the yyyy-mm-ddThh:mm:ssZ format. T indicates the start time, and Z indicates the time zone offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    The current query time
  --limit
    optional    integer    query    **Definition**
    Maximum number of records that can be returned
    **Constraints**
    N/A
    **Range**
    0–1000
    **Default Value**
    1000
  --offset
    optional    integer    query    **Definition**
    Offset. The records after this offset will be queried.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    0
  --start_time
    optional    string    query    **Definition**
    Start time point that the backup can be restored to. The time point is in the yyyy-mm-ddThh:mm:ssZ format. T indicates the start time, and Z indicates the time zone offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    The day before the current query time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListRestoreTime --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListRestoreTime --skeleton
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
hcloud GaussDBforNoSQL ListRestoreTime --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  restorable_time_periods.[N].end_time
    integer    **Definition**
    Restoration end time in the UNIX format (UTC time in milliseconds)
    **Range**
    N/A
  restorable_time_periods.[N].start_time
    integer    **Definition**
    Restoration start time in the UNIX format (UTC time in milliseconds)
    **Range**
    N/A
  total_count
    integer    **Definition**
    Time windows when a backup can be restored
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "restorable_time_periods": [
    {
      "end_time": 1607731200000,
      "start_time": 1607731200000
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
