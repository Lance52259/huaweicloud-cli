# ListAgentInstances

List agent instances. Filtering, sorting, and pagination are supported.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agent_status
    optional    array<string>    query    Agent running status. Multiple statuses can be specified (OR logic):
    - **UNREACHABLE**: An alarm is triggered when three consecutive heartbeat messages are lost (no heartbeat message is reported within 90 seconds).
    - **ERROR**: If the health check of the agent process fails three consecutive times or the process exits abnormally, the system attempts to automatically restart the process.
    - **OFFLINE**: The desktop is being shut down or rebuilt, and heartbeat detection is stopped.
    - **RUNNING**: The heartbeat is normal and the health check of the agent process is passed.
  --agent_version
    optional    string    query    Agent version number for exact search.
  --ai_agent_type
    optional    array<string>    query    Agent type. Multiple types can be specified (OR logic): **OpenClaw**, **OfficeClaw**, or **HermesAgent**.
  --channel_config_status
    optional    array<string>    query    Channel configuration status. Multiple statuses can be specified (OR logic):
    - **UNCONFIGURED**: not configured.
    - **APPLYING**: being configured.
    - **CONFIGURED**: configured.
    - **FAILED**: The configuration failed.
  --create_time_end
    optional    string    query    End time of the creation time range.
  --create_time_start
    optional    string    query    Start time of the creation time range.
  --desktop_connection
    optional    array<string>    query    Desktop connection status. Multiple statuses can be specified (OR logic):
    - **UNREGISTER**: The desktop is not registered. (This status is also displayed after the desktop is shut down.)
    - **REGISTERED**: The desktop has been registered and is waiting for user connection.
    - **CONNECTED**: The user has connected to the desktop and is using it.
    - **DISCONNECTED**: The desktop is disconnected from the client.
  --desktop_id
    optional    string    query    Desktop ID for exact search.
  --desktop_status
    optional    array<string>    query    Desktop running status. Multiple statuses can be specified (OR logic):
    - **ACTIVE**: running.
    - **SHUTOFF**: shut down.
    - **HIBERNATED**: hibernated.
    - **ERROR**: faulty.
  --instance_id
    optional    string    query    Instance ID (exact search).
  --instance_name
    optional    string    query    Instance name (fuzzy search).
  --limit
    optional    integer    query    Number of records on each page.
  --model_config_status
    optional    array<string>    query    Model configuration status. Multiple statuses can be specified (OR logic):
    - **UNCONFIGURED**: not configured.
    - **APPLYING**: being configured.
    - **CONFIGURED**: configured.
    - **FAILED**: The configuration failed.
  --model_group_id
    optional    string    query    Authorized model group ID. Only one ID can be specified.
  --offset
    optional    integer    query    Offset, which starts from **0**.
  --region_id
    optional    array<string>    query    Region ID. Multiple IDs can be specified (OR logic).
  --risk_type
    optional    array<string>    query    Risk type. Multiple types can be specified (OR logic):
    - **MODEL_CONFIG_INCONSISTENT**: inconsistent model configurations.
    - **IM_CHANNEL_CONFIG_INCONSISTENT**: inconsistent IM channel configurations.
  --sort_field
    optional    string    query    Sorting field. The value can be **create_time** (default), **instance_name**, **agent_status**, or **heartbeat_time**.
  --sort_order
    optional    string    query    Sorting order. The value can be **DESC** (default) or **ASC**.
  --tags
    optional    string    query    Filtering by tag. The format is **key1=val1,key2=val2**. Multiple key-value pairs are separated by commas (,).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListAgentInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListAgentInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "agent_status": [
      "value1"
    ],
    "agent_version": "value",
    "ai_agent_type": [
      "value1"
    ],
    "channel_config_status": [
      "value1"
    ],
    "create_time_end": "value",
    "create_time_start": "value",
    "desktop_connection": [
      "value1"
    ],
    "desktop_id": "value",
    "desktop_status": [
      "value1"
    ],
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "model_config_status": [
      "value1"
    ],
    "model_group_id": "value",
    "offset": 1,
    "region_id": [
      "value1"
    ],
    "risk_type": [
      "value1"
    ],
    "sort_field": "value",
    "sort_order": "value",
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListAgentInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  agent_instances.[N].id
    string    Primary key ID.
  agent_instances.[N].instance_id
    string    Agent instance ID.
  agent_instances.[N].instance_name
    string    Instance name.
  agent_instances.[N].desktop_id
    string    Associated desktop ID.
  agent_instances.[N].region_id
    string    Region ID.
  agent_instances.[N].ai_agent_type
    string    Agent type.
  agent_instances.[N].agent_status
    string    Agent running status.
    - **UNREACHABLE**: An alarm is triggered when three consecutive heartbeat messages are lost (no heartbeat message is reported within 90 seconds).
    - **ERROR**: If the health check of the agent process fails three consecutive times or the process exits abnormally, the system attempts to automatically restart the process.
    - **OFFLINE**: The desktop is being shut down or rebuilt, and heartbeat detection is stopped.
    - **RUNNING**: The heartbeat is normal and the health check of the agent process is passed.
  agent_instances.[N].desktop_status
    string    Desktop running status.
    - **ACTIVE**: running.
    - **SHUTOFF**: shut down.
    - **HIBERNATED**: hibernated.
    - **ERROR**: faulty.
  agent_instances.[N].desktop_connection
    string    Desktop connection status.
    - **UNREGISTER**: The desktop is not registered. (This status is also displayed after the desktop is shut down.)
    - **REGISTERED**: The desktop has been registered and is waiting for user connection.
    - **CONNECTED**: The user has connected to the desktop and is using it.
    - **DISCONNECTED**: The desktop is disconnected from the client.
  agent_instances.[N].model_config_status
    string    Model configuration status.
  agent_instances.[N].channel_config_status
    string    Channel configuration status.
    - **UNCONFIGURED**: not configured.
    - **APPLYING**: being configured.
    - **CONFIGURED**: configured.
    - **FAILED**: The configuration failed.
  agent_instances.[N].im_channel_configs.[N]
    array<string>    IM channel configuration ID list.
  agent_instances.[N].create_time
    string    Creation time.
  agent_instances.[N].update_time
    string    Update time.
  agent_instances.[N].product_id
    string    Product ID.
  agent_instances.[N].product_name
    string    Product name.
  agent_instances.[N].image_id
    string    Image ID.
  agent_instances.[N].image_name
    string    Image name.
  agent_instances.[N].desktop_pool_id
    string    Desktop pool ID.
  agent_instances.[N].user_name
    string    Username.
  agent_instances.[N].risks.[N].agent_id
    string    Agent instance ID.
  agent_instances.[N].risks.[N].username
    string    Username.
  agent_instances.[N].risks.[N].create_time
    string    Creation time.
  agent_instances.[N].risks.[N].type
    string    Risk type.
  agent_instances.[N].agent_version
    string    Agent version.
  agent_instances.[N].enterprise_project_id
    string    Enterprise project ID.
  agent_instances.[N].security_policy_control
    integer    Security policy control. **1**: enabled; **0**: disabled.
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agent_instances": [
    {
      "agent_status": "RUNNING",
      "ai_agent_type": "OpenClaw",
      "create_time": "2025-06-01T10:00:00Z",
      "desktop_connection": "connected",
      "desktop_id": "desktop-001",
      "desktop_status": "ACTIVE",
      "id": "1234567890",
      "im_channel_configs": [
        "feishu",
        "dingtalk-connector"
      ],
      "instance_id": "agent-instance-001",
      "instance_name": "test-agent",
      "model_config_status": "configured",
      "product_id": "product-001",
      "region_id": "cn-north-1",
      "update_time": "2025-06-02T08:30:00Z",
      "user_name": "zhangsan"
    },
    {
      "agent_status": "STOPPED",
      "ai_agent_type": "HermesAgent",
      "create_time": "2025-05-20T14:00:00Z",
      "desktop_connection": "disconnected",
      "desktop_id": "desktop-002",
      "desktop_status": "INACTIVE",
      "id": "1234567891",
      "im_channel_configs": [],
      "instance_id": "agent-instance-002",
      "instance_name": "prod-agent",
      "model_config_status": "unconfigured",
      "product_id": "product-002",
      "region_id": "cn-south-1",
      "update_time": "2025-05-21T09:15:00Z",
      "user_name": "lisi"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
