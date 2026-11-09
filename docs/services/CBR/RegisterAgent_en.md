# RegisterAgent

This API is used to register a client during agent installation. This API is called automatically by the Agent. Manual registration is not required.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/agents`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent.agent_id
    required    string    body    Agent ID
  --agent.host_ip
    required    string    body    Host IP address
  --agent.host_name
    required    string    body    Name of the host where the Agent is installed
  --agent.host_os
    required    string    body    Host OS
  --agent.agent_type
    optional    string    body    Agent type, which can be **cloud** (installed on cloud servers) or **native** (installed on local servers)
  --agent.agent_version
    optional    string    body    Agent version
  --agent.host_nickname
    optional    string    body    Host alias
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR RegisterAgent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR RegisterAgent --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agent": {
      "agent_id": "string",
      "agent_type": "string",
      "agent_version": "string",
      "host_ip": "string",
      "host_name": "string",
      "host_nickname": "string",
      "host_os": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR RegisterAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
    "status": "normal",
    "updated_at": "2022-01-30T09:28:09.334153"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
