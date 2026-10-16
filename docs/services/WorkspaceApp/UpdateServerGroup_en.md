# UpdateServerGroup

Modifies a server group.
- > Modifying the image, system disk size, and OU of a server group takes effect only on new servers. Modifying the max. number of sessions resets the routing calculation for new server group accesses from users.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/app-server-groups/{{server_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_group_id
    required    string    path    Unique ID of a server group.
  --app_type
    optional    string    body    Server Group Application Type
    * `SESSION_DESKTOP_APP` - Session desktop app
    * `COMMON_APP` - Common app.
  --description
    optional    string    body    Server group description.
  --image_id
    optional    string    body    Image ID associated with a server group. Updating the ID takes effect only on the cloud server of the group.
  --image_product_id
    optional    string    body    Image product ID of a server group.
  --image_type
    optional    string    body    Image Type
    * `gold` - Marketplace image
    * `public` - Public image
    * `private` - Private image
    * `shared` - Shared image
    * `other` - Others.
  --name
    optional    string    body    Server group name. Requirements:
    1. Contains letters, digits, underscores (_), and hyphens (-). Spaces are not allowed.
    2. Contains 1 to 64 characters.
  --ou_name
    optional    string    body    Default organization name.
  --route_policy.cpu_threshold
    optional    integer    body    CPU usage threshold, in percentage.
  --route_policy.max_session
    optional    integer    body    Maximum number of sessions on a single server.
  --route_policy.mem_threshold
    optional    integer    body    Memory usage threshold (%).
  --server_group_status
    optional    boolean    body    Whether the server is disabled.
    * **true**: enabled
    * **false**: disabled
  --storage_mount_policy
    optional    string    body    Mounting policy of the NAS directory on the application streaming server when a user accesses applications on the server.
    **USER**: mounts only personal directories
    **SHARE**: mounts only shared directories
    **ANY**: no restriction on the mounted directory (Both personal and shared NAS directories are automatically mounted.)
  --system_disk_size
    optional    integer    body    Disk capacity (GB).
  --system_disk_type
    optional    string    body    Disk type. For details about how to obtain available disk types, see parameter **ListVolumeType**. Options:
    **ESSD**: Extreme SSD
    **SSD**: Ultra-high I/O
    **GPSSD**: General-purpose SSD
    **SAS**: High I/O
    **SATA**: Common I/O
```

## Examples

1. Run `hcloud WorkspaceApp UpdateServerGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UpdateServerGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_type": "value",
    "description": "value",
    "image_id": "value",
    "image_product_id": "value",
    "image_type": "value",
    "name": "value",
    "ou_name": "value",
    "route_policy": {
      "cpu_threshold": 1,
      "max_session": 1,
      "mem_threshold": 1
    },
    "server_group_status": true,
    "storage_mount_policy": "value",
    "system_disk_size": 1,
    "system_disk_type": "value"
  },
  "path": {
    "project_id": "value",
    "server_group_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp UpdateServerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
