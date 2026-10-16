# UpdateAgent

This API is used to change the status of a client.

- Service: CBR (CBR)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/agents/{{agent_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_id
    required    string    path    -
  --agent.status
    required    string    body    Agent status. Only **uninstalled** is supported currently. This status is automatically triggered when the client is removed.
```

## Examples

```bash
hcloud CBR UpdateAgent --cli-profile=profileName --project_id=value --agent_id=value --agent.status=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  agent.created_at
    string    Time when the Agent was installed
  agent.updated_at
    string    Time when the Agent was updated
  agent.agent_id
    string    Agent ID
  agent.agent_version
    string    Agent version
  agent.agent_type
    string    Agent type
  agent.host_name
    string    Name of the host where the Agent is installed
  agent.host_nickname
    string    Host alias
  agent.host_ip
    string    Host IP address
  agent.host_os
    string    Host OS
  agent.status
    string    Agent status
  agent.last_active_time
    string    Time when the Agent was last activated
  agent.paths.[N].id
    string    Path ID
  agent.paths.[N].status
    string    Path status, which can either be **available** or **remove**
  agent.paths.[N].agent_id
    string    ID of the Agent to which the path belongs
  agent.paths.[N].dir_path
    string    Path details
  agent.paths.[N].exclude_paths
    string    List of excluded directories. Use commas (,) to separate multiple paths.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agent": {
    "agent_id": "489654f2-363b-4ebf-966a-bdf079d97114",
    "agent_type": "native",
    "agent_version": "1.0.0",
    "created_at": "2022-01-30T09:28:09.334153",
    "host_ip": "192.168.10.144",
    "host_name": "ecs-0001",
    "host_nickname": "",
    "host_os": "linux",
    "last_active_time": "2022-01-30T09:28:08.959908",
    "paths": [
      {
        "agent_id": "0cba3ff9-f836-4178-9ce8-91dc8026321c",
        "dir_path": "/opt/huaweicloud/cbragent/lib",
        "id": "5684b0fb-44c8-4c70-bb59-b03ec2738360",
        "status": "available"
      },
      {
        "agent_id": "0cba3ff9-f836-4178-9ce8-91dc8026321c",
        "dir_path": "/opt/backup",
        "id": "1ad949d5-c955-4995-8c28-60fc8b110a21",
        "status": "available"
      }
    ],
    "status": "uninstall",
    "updated_at": "2022-01-30T09:28:09.334153"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
