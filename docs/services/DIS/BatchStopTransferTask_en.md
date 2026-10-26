# BatchStopTransferTask

This API is used to pause dump tasks.

- Service: DIS (DIS)
- API Version: v2
- Request: `POST 01 /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
