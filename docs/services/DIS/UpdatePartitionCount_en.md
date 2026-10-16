# UpdatePartitionCount

This API is used to change the number of partitions in a specific stream.

- Service: DIS (DIS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/streams/{{stream_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --stream_name
    required    string    path    Name of the stream whose partition quantity needs to be changed
  --stream_name
    required    string    body    Name of the stream whose partition quantity needs to be changed
  --target_partition_count
    required    integer    body    Number of the target partitions.
    
    The value is an integer greater than 0.
    
    If the value is greater than the number of current partitions, scaling-up is required. If the value is less than the number of current partitions, scale-down is required.
    
    Notes:
    
    Each stream can be scaled up and down a total of five times within one hour. After the stream is successfully scaled up or down, it cannot be scaled up or down again within the next one hour.
```

## Examples

```bash
hcloud DIS UpdatePartitionCount --cli-profile=profileName --project_id=value --stream_name=value --stream_name=value --target_partition_count=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
