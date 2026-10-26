# BatchStopJobs

This API is used to pause tasks in batches.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-pause-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].job_id
    required    string    body    Task ID.
  --jobs.[N].pause_mode
    required    string    body    Pause type. target: Stop replay. all: Stop log capturing and replay.
```

## Examples

```bash
hcloud DRS BatchStopJobs/v3 --cli-profile=profileName --project_id=value --jobs.[N].job_id=value --jobs.[N].pause_mode=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].id
    string    Task ID.
  results.[N].status
    string    Pause result.
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
  count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "results": [
    {
      "id": "8d0e8e36-a618-490d-8a46-8c61ac9jb502",
      "status": "success"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
