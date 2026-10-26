# ListAuditAgent

Querying the Database Agent List

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v2/{{project_id}}/{{instance_id}}/audit/agents`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    ** Restrictions**:
    N/A
    **Range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    ** Default value**:
    N/A
  --db_id
    required    string    query    Database ID, which can be obtained from the ID field of the API for querying the database list.
  --limit
    optional    string    query    **Definition**:
    Number of records queried on each page.
    ** Restrictions**:
    Only integers greater than 0 are supported.
    **Range**:
    Greater than 0 and less than or equal to 10000
    ** Default value**:
    The default value is 100.
  --offset
    optional    string    query    **Definition**:
    Pagination offset. The query starts from the next piece of data indexed by this parameter.
    ** Restrictions**:
    Only integers greater than or equal to 0 are supported.
    **Range**:
    Greater than or equal to 0
    ** Default value**:
    The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS ListAuditAgent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS ListAuditAgent --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_id": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS ListAuditAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  agents.[N].agent_id
    string    agent ID
  agents.[N].agent_type
    string    Agent type. The value can be:
    - DB: database
    - APP: application
  agents.[N].agent_os
    string    agent OS
  agents.[N].agent_ip
    string    IP address of the node where the agent is installed
  agents.[N].mem_threshold
    integer    Memory Threshold
  agents.[N].cpu_threshold
    integer    CPU Threshold
  agents.[N].status
    integer    Agent status.
    - **1**: enabled
    - **0**: disabled
  agents.[N].agent_nic
    string    Agent NIC
  agents.[N].db_name
    string    Database name
  agents.[N].datacap_status
    integer    Status of capturing data flows. The options are as follows:
    - **1**: running
    - **2**: hibernating
    - **3**: stopped
    - **4**: abnormal
  agents.[N].agent_url
    string    Agent installation address
  agents.[N].universal
    boolean    CCE scenario or not
  agents.[N].sha256
    string    SHA256 Value
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agents": [
    {
      "agent_id": "X1miCo8BDdIO3rwSbhug",
      "agent_ip": "2407:c080:11f0:23b:59d5:7ddf:5650:447b",
      "agent_nic": "",
      "agent_os": "LINUX64_X86",
      "agent_type": "DB",
      "agent_url": "/opt/dbss_audit/audit_server/agent/",
      "cpu_threshold": 80,
      "datacap_status": 1,
      "db_name": "",
      "mem_threshold": 80,
      "sha256": "2619a4fc8ff3b3dda48c4347630bc8d7ece2e1f046eab7ac044e7d0df49886e3",
      "status": 1,
      "universal": false
    }
  ]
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
