# AttachDevServerVolume

This API is used to mount an additional disk to a Lite Server. It is used when you need to expand the storage space of a Lite Server to meet larger data storage requirements. Before using this API, ensure that the Lite Server has been created and is running or stopped, you have the permission to mount disks, and the specified disk exists and is not used by other servers. After the mounting, the disk is mounted to the Lite Server, and you can access and use the new storage space. If the Lite Server does not exist, the specified disk does not exist or is in use, or you do not have the required permission, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dev-servers/{{id}}/attachvolume`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Lite Server instance ID.
    **Constraints**: N/A
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
    **Default Value**: N/A
  --volume_id
    required    string    body    **Parameter description**: ID of the disk to be attached.
    **Constraints**: N/A.
    ** Value range: **:^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$.
    **Default value * *: N/A.
```

## Examples

```bash
hcloud ModelArts AttachDevServerVolume --cli-profile=profileName --project_id=value --id=value --volume_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  operation_id
    string    **Parameter description**: operation ID.
    ** Value range: **:^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$.
  operation_status
    string    **Parameter description**: operation status.
    **Value Range**:
    - Pending to be processed
    - Running
    -Success succeeded.
    - failed.
  operation_type
    string    **Parameter description**: operation type.
    **Value range: node_attach_volume
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operation_id": "b894b879-a3c0-49ee-b5cb-92202b2794e2",
  "operation_status": "pending",
  "operation_type": "node_attach_volume"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
