# DeleteTranscodingTask

This API is used to cancel a transcoding task. You can only cancel the queuing transcoding tasks. A transcoding task that has started or completed cannot be canceled.


- Service: MPC (MPC)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/transcodings`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --task_id
    required    integer    query    Task ID returned when a transcoding task is successfully created
```

## Examples

```bash
hcloud MPC DeleteTranscodingTask --cli-profile=profileName --project_id=value --task_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "MPC.10212",
  "error_msg": "Operation failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
