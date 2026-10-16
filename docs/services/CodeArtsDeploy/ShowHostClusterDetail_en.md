# ShowHostClusterDetail

Query host cluster detail by host cluster ID.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/resources/host-groups/{{group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    Host cluster ID
```

## Examples

```bash
hcloud CodeArtsDeploy ShowHostClusterDetail --cli-profile=profileName --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  result.id
    string    Host cluster ID
  result.name
    string    Host cluster name
  result.os
    string    Operating system: windows|linux
  result.slave_cluster_id
    string    Specifies the slave cluster ID. If the default value is null, the default slave cluster is used. If the value is user-defined, the slave cluster ID is used.
  result.created_by.user_id
    string    User ID
  result.created_by.user_name
    string    User Name
  result.description
    string    Description of Host Cluster
  result.permission.can_view
    boolean    Indicates whether the user has the view permission.
  result.permission.can_edit
    boolean    Indicates whether the user has the edit permission.
  result.permission.can_delete
    boolean    Indicates whether the user has the deletion permission.
  result.permission.can_add_host
    boolean    Indicates whether the user has the permission to add hosts
  result.permission.can_manage
    boolean    Indicates whether the user has the management permission.
  result.permission.can_copy
    boolean    Indicates whether the user has the copy permission.
  result.nick_name
    string    Creator name
  result.is_proxy_mode
    integer    Indicates whether the host-cluster is proxy mode, 1:true; 0:false
  result.created_time
    string    created time
  result.updated_time
    string    update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "created_by": {
      "user_id": "6baa7454109d47c192f22078fe6cda20",
      "user_name": "devcloud_devcloud_l00490255_01"
    },
    "created_time": "2021-04-01 17:05:53",
    "description": "11122211",
    "id": "ab7647b0863c4e969c8949d38d591339",
    "is_proxy_mode": 0,
    "name": "test",
    "nick_name": "A-B side account",
    "os": "linux",
    "permission": {
      "can_add_host": true,
      "can_copy": true,
      "can_delete": true,
      "can_edit": true,
      "can_manage": true,
      "can_view": true
    },
    "slave_cluster_id": "",
    "updated_time": "2021-04-21 14:29:14"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
