# ShowK8sContainerDetail

This API is used to query container details.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/kubernetes/container/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --container_id
    required    string    query    Container ID
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ShowK8sContainerDetail --cli-profile=profileName --project_id=value --container_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  service_name
    string    Service name.
  service_username
    string    Service subscriber name.
  service_password
    string    Service password.
  service_port_list.[N].desc
    string    Service name
  service_port_list.[N].type
    string    **Definition**
    Type.
    **Constraints**
    N/A
    **Range**
      - ** http**: HTTP port
      - ** https**: HTTPS port
    
    **Default Value**
    N/A
  service_port_list.[N].protocol
    string    The default value is **tcp**. The value can be **tcp** or **udp**.
  service_port_list.[N].user_port
    integer    User Port
  service_port_list.[N].port
    integer    Internal port of the container
  enable_simulate
    string    Data simulation, which is disabled by default. After this function is enabled, simulation data will be injected to the sandbox.
    - open: enabled
    - close: disabled
  hosts
    string    Sandbox domain name. Use commas (,) to separate domain names.
  extra.openvpn.outside_ip
    string    Mapping IP address
  extra.openvpn.outside_port
    string    Mapped port
  extra.linux.os
    string    OS.
    - ubt : ubuntu
    - centos : centos
    - debian
    - redhat
    - opensuse
    - kylin
    - uos
    - euleros
  extra.rdp.proto_env
    string    Protocol type. The value can be:
    - 0: protocol simulation
    - 1: system simulation
  extra.rdp.system
    string    System type, which is used for system simulation.
    - win7 : win 7
    - win8 : win 8
    - win10 : win 10
    - win-server2012 : win-server 2012
    - win-server2016 : win-server 2016
  extra.mysql.custom_path
    string    Custom containment path
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable_simulate": "open",
  "extra": {
    "linux": {
      "os": "centos"
    },
    "mysql": {
      "custom_path": "xxx"
    },
    "openvpn": {
      "outside_ip": "xxx",
      "outside_port": "xxx"
    },
    "rdp": {
      "proto_env": "1",
      "system": "win7"
    }
  },
  "hosts": "xxx",
  "service_name": "xxx",
  "service_password": "xxx",
  "service_port_list": [
    {
      "desc": null,
      "port": 111,
      "protocol": "tcp",
      "type": "https",
      "user_port": 111
    }
  ],
  "service_username": "xxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
