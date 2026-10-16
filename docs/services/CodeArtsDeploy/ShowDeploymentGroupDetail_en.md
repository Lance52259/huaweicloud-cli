# ShowDeploymentGroupDetail

This interface is used to query details about a host cluster based on the host cluster ID. This interface will no longer be maintained after September 30, 2024. You are advised to use the ShowHostClusterDetail interface of the new version.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v2/host-groups/{{group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    Specifies the host cluster ID.
```

## Examples

```bash
hcloud CodeArtsDeploy ShowDeploymentGroupDetail --cli-profile=profileName --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  group_id
    string    Specifies the host cluster ID.
  created_time
    string    Creat time.
  updated_time
    string    Time when the gateway response was last modified.
  host_count
    integer    Specifies the number of hosts in a host cluster. A maximum of 200 hosts can be added to a host cluster.
  project_name
    string    Project name.
  name
    string    Host Cluster Name.
  region_name
    string    Specifies the site information.
  project_id
    string    Project ID.
  os
    string    Operating system: windows|linux
  auto_connection_test_switch
    integer    The automatic test function has been removed. This field is invalid.
  slave_cluster_id
    string    ID of the slave cluster. If the default value is null, the default slave cluster is used. If the value is customized, the slave cluster ID is used.
  nick_name
    string    Nickname of the user.
  created_by.user_id
    string    User ID
  created_by.user_name
    string    User Name
  updated_by.user_id
    string    User ID
  updated_by.user_name
    string    User Name
  description
    string    Description
  permission.can_view
    boolean    Indicates whether the user has the view permission.
  permission.can_edit
    boolean    Permission for Editing Indicator Data Involved or Note
  permission.can_delete
    boolean    Indicates whether the user has the deletion permission.
  permission.can_add_host
    boolean    Whether the user has the permission to add hosts
  permission.can_manage
    boolean    Indicates whether the user has the management permission.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auto_connection_test_switch": 0,
  "created_by": {
    "user_id": "6baa7454109d47c192f22078fe6cda20",
    "user_name": "devcloud_devcloud_l00490255_01"
  },
  "created_time": "2021-04-01 17:05:53",
  "description": "11122211",
  "group_id": "ab7647b0863c4e969c8949d38d591339",
  "host_count": 1,
  "name": "test",
  "nick_name": "A-B side account",
  "os": "linux",
  "permission": {
    "can_add_host": true,
    "can_delete": true,
    "can_edit": true,
    "can_manage": true,
    "can_view": true
  },
  "project_id": "6039d4480efc4dddb178abff98719913",
  "region_name": "cn-north-7",
  "slave_cluster_id": "",
  "updated_by": {
    "user_id": "6baa7454109d47c192f22078fe6cda20",
    "user_name": "devcloud_devcloud_l00490255_01"
  },
  "updated_time": "2021-04-21 14:29:14"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
