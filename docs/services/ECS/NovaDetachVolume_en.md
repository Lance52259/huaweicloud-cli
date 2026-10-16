# NovaDetachVolume

This API is used to detach a disk from an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `DELETE /v2.1/{{project_id}}/servers/{{server_id}}/os-volume_attachments/{{volume_id}}`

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
    required    string    path    Specifies the volume ID.
  --delete_flag
    optional    integer    query    Specifies whether to support forcible online disk detachment.
    
    The default value is 0. 1 indicates that the disk can be forcibly detached online.
```

## Examples

```bash
hcloud ECS NovaDetachVolume --cli-profile=profileName --project_id=value --server_id=value --volume_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
