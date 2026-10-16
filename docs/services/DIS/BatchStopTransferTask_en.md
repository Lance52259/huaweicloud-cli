# BatchStopTransferTask

This API is used to pause dump tasks.

- Service: DIS (DIS)
- API Version: v2
- Request: `POST 01 /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --stream_name
    required    string    path    Name of the stream to be queried
  --action
    required    string    body    Dump task operation. Currently, the following operation is supported:
    
    - **stop**: stopping dump tasks
  --tasks.[N].id
    required    string    body    Dump task ID
```

## Examples

```bash
hcloud DIS BatchStopTransferTask --cli-profile=profileName --project_id=value --stream_name=value --action=value --tasks.[N].id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
