# AddAuditAgentNew

Adding an Audit Database Agent

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v3/{{project_id}}/audit/{{instance_id}}/agents`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    ** Parameter description**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    ** Restrictions**:
    N/A
    ** Value range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    ** Default value**:
    N/A
  --agent_os
    required    string    body    Agent OS type. The value can be:
    - LINUX64_X86
    - LINUX64_ARM
    - WINDOWS64
  --agent_type
    required    string    body    Agent type. The value can be:
    - APP: application end
    - DB: database
  --db_id
    required    string    body    Database ID, which can be obtained from the ID field of the API for querying the database list.
  --mode
    required    integer    body    Mode
    - 0: Create an agent.
    - 1: Select an existing agent.
  --agent_id
    optional    string    body    Mandatory when an existing agent is selected
  --agent_ip
    optional    string    body    Agent IP address. This is mandatory when node type is set to Application.
  --agent_nic
    optional    string    body    Name of the agent audit NIC
  --cpu_threshold
    optional    integer    body    CPU threshold
  --mem_threshold
    optional    integer    body    Memory Threshold
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS AddAuditAgentNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS AddAuditAgentNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agent_id": "string",
    "agent_ip": "string",
    "agent_nic": "string",
    "agent_os": "LINUX64_X86",
    "agent_type": "DB",
    "cpu_threshold": 80,
    "db_id": "Gadr-Y4B51p4J06s5s5B",
    "mem_threshold": 80,
    "mode": 0
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS AddAuditAgentNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Operation result.
    - **SUCCESS**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "SUCCESS"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
