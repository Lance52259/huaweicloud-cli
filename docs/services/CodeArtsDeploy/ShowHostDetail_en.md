# ShowHostDetail

Query host details by host ID.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/resources/host-groups/{{group_id}}/hosts/{{host_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    Host cluster ID
  --host_id
    required    string    path    Host ID
```

## Examples

```bash
hcloud CodeArtsDeploy ShowHostDetail --cli-profile=profileName --group_id=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  result.host_id
    string    Host ID
  result.ip
    string    Host IP address
  result.os
    string    Host Operating System
  result.port
    integer    SSH port
  result.authorization.username
    string    User name. The value can contain letters, digits, hyphens (-), underscores (_), and periods (.).
  result.authorization.password
    string    Password. When the authentication type is 0, the password is mandatory.
  result.authorization.private_key
    string    Key. When the authentication type is 1, the key is mandatory.
  result.authorization.trusted_type
    integer    Authentication type. The value 0 indicates password authentication, and the value 1 indicates key authentication.
  result.permission.can_view
    boolean    Indicates whether the user has the view permission.
  result.permission.can_edit
    boolean    Indicates whether the user has the edit permission.
  result.permission.can_delete
    boolean    Indicates whether the user has the deletion permission.
  result.permission.can_add_host
    boolean    Indicates whether the user has the permission to add hosts
  result.permission.can_copy
    boolean    Indicates whether the user has the permission to copy hosts
  result.group_id
    string    Host cluster ID
  result.host_name
    string    Host name
  result.as_proxy
    boolean    Indicates whether the host is an agent host.
  result.proxy_host_id
    string    Proxy host id
  result.owner_name
    string    Creator name
  result.connection_status
    string    Connection status
  result.create_time
    string    Created time
  result.update_time
    string    Updated time
  result.lastest_connection_time
    string    Latest connection time
  result.connection_result
    string    Connection result
  result.install_icagent
    boolean    Application Operations Management (AOM) is enabled for free to provide metric monitoring, log query, and alarm functions. (The ICAgent is automatically installed and supports only HUAWEI CLOUD Linux hosts.)
  result.nick_name
    string    Creator name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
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
    "owner_name": "devcloud_devcloud_l00490255_01",
    "permission": {
      "can_add_host": true,
      "can_copy": true,
      "can_delete": true,
      "can_edit": true,
      "can_view": true
    },
    "port": 22,
    "proxy_host": null,
    "proxy_host_id": null,
    "update_time": "2021-05-13 09:35:41"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
