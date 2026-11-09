# BatchSetSpeed

This API is used to enable or disable flow control for tasks. By default, the migration speed is not limited after a task is created.- **Control**: You can customize the maximum migration speed.- **No control**: The migration speed is not limited and the outbound bandwidth of the source database is maximally used, which drives up read consumption on the source database accordingly. For example, if the outbound bandwidth of the source database is 100 MB/s and 80% bandwidth is used, the I/O consumption on the source database is 80 MB/s.

- Service: DRS (DRS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/jobs/batch-limit-speed`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --speed_limits.[N].job_id
    required    string    body    Task ID.
  --speed_limits.[N].speed_limit.[N].begin
    required    string    body    Start time (UTC) of flow control. The start time is an integer in hh:mm format and the minutes part is ignored. hh indicates the hour, for example, 01:00.
  --speed_limits.[N].speed_limit.[N].end
    required    string    body    End time. It is the UTC time and must end with 59 in minute section. The format is hh:mm, and the hour consists of two digits, for example, 05:59.
  --speed_limits.[N].speed_limit.[N].speed
    required    string    body    Flow control. The value ranges from 1 to 9999, in MB/s.
  --speed_limits.[N].speed_limit.[N].is_utc
    optional    boolean    body    Whether the UTC time is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchSetSpeed/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchSetSpeed/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "speed_limits": [
      {
        "job_id": "string",
        "speed_limit": [
          {
            "begin": "string",
            "end": "string",
            "is_utc": true,
            "speed": "string"
          }
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchSetSpeed/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  results.[N].id
    string    Task ID.
  results.[N].status
    string    Indicates the status.
    - success: success
    - failed: failed
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "results": [
    {
      "id": "efa2bd29-8780-494f-a2ee-188b003ejb11",
      "status": "success"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
