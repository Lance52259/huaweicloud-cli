# ShowDeploymentHostDetail

This interface is used to query host details based on the host ID. This interface will no longer be maintained after September 30, 2024. You are advised to use the ShowHostDetail interface of the new version.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v2/host-groups/{{group_id}}/hosts/{{host_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    Specifies the host cluster ID.
  --host_id
    required    string    path    Host ID
```

## Examples

```bash
hcloud CodeArtsDeploy ShowDeploymentHostDetail --cli-profile=profileName --group_id=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  group_id
    string    Specifies the host cluster ID.
  host_name
    string    Host Name
  ip
    string    Enter an elastic IP address in the format of 161.17.101.12.
  port
    integer    SSH port, for example, 22.
  os
    string    Operating system: Windows or Linux, which must be the same as that of the host cluster.
  as_proxy
    boolean    Indicates whether the host is an agent host.
  proxy_host_id
    string    Agent ID
  authorization.username
    string    User name. The value can contain letters, digits, hyphens (-), underscores (_), and periods (.).
  authorization.password
    string    Password. When the authentication type is 0, the password is mandatory.
  authorization.private_key
    string    Key. When the authentication type is 1, the key is mandatory.
  authorization.trusted_type
    integer    Authentication type. The value 0 indicates password authentication, and the value 1 indicates key authentication.
  install_icagent
    boolean    Application Operations Management (AOM) is enabled for free to provide metric monitoring, log query, and alarm functions. (The ICAgent is automatically installed and supports only HUAWEI CLOUD Linux hosts.)
  host_id
    string    Indicates host ID.
  group_name
    string    Host Cluster Name
  project_id
    string    Project ID
  project_name
    string    Project name
  permission.can_view
    boolean    Indicates whether the user has the view permission.
  permission.can_edit
    boolean    Permission for Editing Indicator Data Involved or Note
  permission.can_delete
    boolean    Indicates whether the user has the deletion permission.
  permission.can_add_host
    boolean    Whether the user has the permission to add hosts
  permission.can_connection_test
    boolean    Indicates whether to test the host connectivity permission.
  update_time
    string    Update time
  lastest_connection_time
    string    Last connection time
  connection_status
    string    Connection status
  owner_name
    string    Owner name
  updator_id
    string    Updater ID
  create_time
    string    Creation time
  nick_name
    string    Alias
  owner_id
    string    Owner ID
  updator_name
    string    Updater name
  connection_result
    string    Connection result
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "as_proxy": false,
  "authorization": {
    "password": null,
    "private_key": null,
    "trusted_type": 0,
    "username": "root"
  },
  "connection_result": "Connection succeeded",
  "connection_status": "success",
  "create_time": "2021-05-13 09:35:41",
  "group_id": "ab7647b0863c4e969c8949d38d591339",
  "host_id": "300d6d2e53624d0da08b182099ad10f7",
  "host_name": "100.101.28.215",
  "install_icagent": false,
  "ip": "100.101.28.215",
  "lastest_connection_time": "2021-05-13 09:36:11",
  "nick_name": "A-B side account",
  "os": "linux",
  "owner_id": "6baa7454109d47c192f22078fe6cda20",
  "owner_name": "devcloud_devcloud_l00490255_01",
  "permission": {
    "can_add_host": true,
    "can_connection_test": true,
    "can_delete": true,
    "can_edit": true,
    "can_view": true
  },
  "port": 22,
  "proxy_host_id": null,
  "update_time": "2021-05-13 09:35:41",
  "updator_id": "6baa7454109d47c192f22078fe6cda20",
  "updator_name": "devcloud_devcloud_l00490255_01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
