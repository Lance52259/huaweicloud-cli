# UpdateServerGroup

Modifies a server group.
- > Modifying the image, system disk size, and OU of a server group takes effect only on new servers. Modifying the max. number of sessions resets the routing calculation for new server group accesses from users.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/app-server-groups/{{server_group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --route_policy.gpu_threshold
    optional    integer    body    GPU usage threshold, in percentage.
  --route_policy.max_session
    optional    integer    body    Maximum number of sessions on a single server.
  --route_policy.mem_threshold
    optional    integer    body    Memory usage threshold, in percentage.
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp UpdateServerGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UpdateServerGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_type": "SESSION_DESKTOP_APP",
    "description": "Software Development Application Server Group of *XXX* Company",
    "image_id": "a6ea73e0-9f4b-11ec-b909-0242ac120002",
    "image_product_id": "a6ea73e0-9f4b-11ec-b909-0242ac120002",
    "image_type": "private",
    "name": "Server group for process development application",
    "ou_name": "wksappusers",
    "route_policy": {
      "cpu_threshold": 85,
      "gpu_threshold": 85,
      "max_session": 2,
      "mem_threshold": 85
    },
    "server_group_status": true,
    "storage_mount_policy": "ANY",
    "system_disk_size": 10,
    "system_disk_type": "SSD"
  },
  "path": {
    "project_id": "value",
    "server_group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp UpdateServerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
