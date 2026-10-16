# ShowHistoryRunInfo

This API is used to query the offline report list of a PerfTest task.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/tasks/history-run-list/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    integer    path    Task ID.
```

## Examples

```bash
hcloud CPTS ShowHistoryRunInfo --cli-profile=profileName --project_id=value --task_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "log_list": [
    {
      "continue_time": 595,
      "end_time": "2022-07-20T17:11:52+08:00",
      "name": "temp_name_2022-07-20T17:01:57+08:00",
      "parallel": false,
      "run_id": 48105,
      "run_type": 1,
      "start_time": "2022-07-20T17:01:57+08:00",
      "temp_names": [
        {
          "name": "temp_name"
        }
      ]
    }
  ],
  "message": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
