# ListAgentStatus

This API is used to query the Agent (including the uniagent) statuses.

- Service: CES (CES)
- API Version: v3
- Request: `POST /v3/{{project_id}}/agent-status/batch-query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_ids.[N]
    required    array<string>    body    Specifies the cloud server ID.
  --extension_name
    optional    string    body    **Definition**
    Plug-in name. If this parameter is not specified, all plug-ins are queried.
    **Constraints**
    Only the telescope plug-in can be queried.
    **Range**
    - **telescope**: server monitoring plug-in
    **Default Value**
    **telescope**
  --extension_status
    optional    string    body    **Definition**
    Plug-in status. If this parameter is not specified, all states are queried.
    **Constraints**
    N/A
    **Range**
    - **none**: not installed
    - **running**
    - **stopped**
    - **fault**: process fault. The desired plug-in is not running. This is a fault from the client.
    - **unknown**: heartbeat fault. No heartbeat data is reported. This is a type of connection loss.
    **Default Value**
    N/A
  --uniagent_status
    optional    string    body    **Definition**
    UniAgent running status. If this parameter is not specified, all states are queried.
    **Constraints**
    N/A
    **Range**
    - **none**: not installed
    - **running**
    - **silent**: silent state, which is used for emergency workaround during large-scale plug-in failures. The system forcefully stops the telescope process and retains only the UniAgent heartbeat function.
    - **unknown**: heartbeat fault. No heartbeat data is reported. This is a type of connection loss.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListAgentStatus/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListAgentStatus/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "extension_name": "telescope",
    "extension_status": "none",
    "instance_ids": [
      {}
    ],
    "uniagent_status": "none"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListAgentStatus/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  agent_status.[N].instance_id
    string    **Definition**
    Server ID.
    **Range**
    The value allows 1 to 64 characters and can only contain letters, digits, and hyphens (-).
  agent_status.[N].uniagent_status
    string    **Definition**
    UniAgent status.
    **Range**
    - **none**: not installed
    - **running**
    - **silent**: silent state, which is used for emergency workaround during large-scale plug-in failures. The system forcefully stops the telescope process and retains only the UniAgent heartbeat function.
    - **unknown**: heartbeat fault. No heartbeat data is reported. This is a type of connection loss.
  agent_status.[N].extensions.[N].name
    string    **Definition**
    Plug-in name.
    **Range**
    1 to 64 characters
  agent_status.[N].extensions.[N].status
    string    **Definition**
    Plug-in status.
    **Range**
    - **none**: not installed
    - **running**
    - **stopped**
    - **fault**: process exception
    - **unknown**: connection exception
  agent_status.[N].extensions.[N].version
    string    **Definition**
    Plug-in version.
    **Range**
    1 to 32 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agent_status": [
    {
      "extensions": [
        {
          "name": "telescope",
          "status": "none",
          "version": "2.5.6"
        }
      ],
      "instance_id": "111111111111",
      "uniagent_status": "none"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "taskmgr.0005",
  "error_msg": "Some content in message body is not correct."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "taskmgr.0003",
  "error_msg": "Authentication fails or the authentication information is not provided"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "taskmgr.0007",
  "error_msg": "The authentication information is incorrect or the service invoker does not have sufficient rights."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "taskmgr.0001",
  "error_msg": "Internal service error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
