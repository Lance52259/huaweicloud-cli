# DetachDevServerVolume

This API is used to unmount a disk from a Lite Server. It is used when you need to release storage resources or reallocate disks. Before using this API, ensure that the Lite Server has been created and is running or stopped, you have the permission to unmount disks, and the specified disk has been mounted to the server. After the unmounting, the disk is unmounted from the Lite Server, and you can mount the disk to another server or perform other operations. If the Lite Server does not exist, the specified disk is not mounted to the server, or you do not have the required permission, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/dev-servers/{{id}}/detachvolume/{{volume_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Lite Server instance ID.
    **Constraints**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
    **Range**: N/A
    **Default Value**: N/A
  --volume_id
    required    string    path    **Definition**: ID of the disk to be detached
    **Constraints**: [a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts DetachDevServerVolume --cli-profile=profileName --project_id=value --id=value --volume_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  operation_id
    string    **Definition**: Operation ID.
    **Range**: [8, 36]
  operation_status
    string    **Definition**: Operation status.
    **Range**: [8, 36]
  operation_type
    string    **Definition**: Operation type.
    **Range**: [8, 36]
  operation_error.code
    string    **Definition**: Error code.
    **Range**: 8 to 36 characters
  operation_error.message
    string    **Definition**: Error message.
    **Range**: 2 to 512 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"operation_id\": \"UUID\",\n    \"operation_status\": \"running\",\n    \"operation_type\": \"node_detach_volume\",\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
