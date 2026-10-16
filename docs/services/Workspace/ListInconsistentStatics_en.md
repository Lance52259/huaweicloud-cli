# ListInconsistentStatics

Queries the differences between desktops in a desktop pool.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktop-pools/{{pool_id}}/inconsistent-statics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the desktop pool ID.
```

## Examples

```bash
hcloud Workspace ListInconsistentStatics --cli-profile=profileName --project_id=value --pool_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  product_id
    integer    Number of desktops whose product IDs are inconsistent with desktop pool package IDs.
  image_id
    integer    Number of desktops whose image IDs are inconsistent with desktop pool image IDs.
  disk_num
    integer    Number of desktops whose data disk quantity is inconsistent with that in the desktop pool configuration.
  disk_size
    integer    Number of desktops whose accumulated disk capacity is inconsistent with that in the desktop pool configuration.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "disk_num": 3,
  "disk_size": 4,
  "image_id": 2,
  "product_id": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
