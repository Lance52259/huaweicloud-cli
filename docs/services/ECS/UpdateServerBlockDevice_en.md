# UpdateServerBlockDevice

Modifying a Single Disk Attached to an ECS. Currently, only the delete_on_termination parameter can be modified.

- Service: ECS (ECS)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/cloudservers/{{server_id}}/block_device/{{volume_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --volume_id
    required    string    path    Specifies the disk ID.
  --block_device.delete_on_termination
    required    boolean    body    Specifies whether the disk attached to the ECS is deleted when the ECS is deleted. 
    -  true: The disk is deleted when the ECS is deleted. 
    -  false: The disk is not deleted when the ECS is deleted. 
    
    > NOTE: 
    >
    > Yearly/monthly-billed disks cannot be modified. 
    > Shared disks cannot be modified.
```

## Examples

```bash
hcloud ECS UpdateServerBlockDevice --cli-profile=profileName --project_id=value --server_id=value --volume_id=value --block_device.delete_on_termination=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
