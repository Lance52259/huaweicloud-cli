# UpdateFlowLog

This API is used to update a VPC flow log.

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/fl/flow_logs/{{flowlog_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --flowlog_id
    required    string    path    Unique identifier of a VPC flow log
  --flow_log.admin_state
    optional    boolean    body    Whether to enable VPC flow log.
    If the value is true, the VPC flow log is enabled. If the value is false, the VPC flow log is disabled.
  --flow_log.description
    optional    string    body    VPC flow log description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --flow_log.name
    optional    string    body    VPC flow log name
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC UpdateFlowLog/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC UpdateFlowLog/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "flow_log": {
      "admin_state": true,
      "description": "string",
      "name": "string"
    }
  },
  "path": {
    "flowlog_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC UpdateFlowLog/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flow_log.id
    string    Unique identifier of a VPC flow log
  flow_log.name
    string    VPC flow log name
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  flow_log.tenant_id
    string    Project ID
  flow_log.description
    string    VPC flow log description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  flow_log.resource_type
    string    Type of resource on which to create a VPC flow log.
    The value can be Port, Network, or VPC.
    Constraints: If resource_type is set to Port, the port must belong to a C3, S3, or M3 VM.
  flow_log.resource_id
    string    Unique ID of the resource.
  flow_log.traffic_type
    string    Type of traffic to log.
    The value can be:
        all: Both accepted and rejected traffic of the specified resource will be logged.
        accept: Only accepted inbound and outbound traffic of the specified resource will be logged.
        reject: Only rejected inbound and outbound traffic of the specified resource will be logged.
  flow_log.log_group_id
    string    Log group ID
    Obtain the log group ID from the Log Tank Service (LTS). For details, see the Log Tank Service User Guide.
  flow_log.log_topic_id
    string    Log topic ID
    Obtain the log topic ID from the Log Tank Service (LTS). For details, see the Log Tank Service User Guide.
  flow_log.log_store_type
    string    Storage type of the flow log.
    Value range:
        lts: The storage type is LTS.
  flow_log.created_at
    string    Time when the resource is created.
  flow_log.updated_at
    string    Time when the resource was last updated
  flow_log.admin_state
    boolean    Whether to enable VPC flow log.
    If the value is true, the VPC flow log is enabled. If the value is false, the VPC flow log is disabled.
  flow_log.status
    string    VPC flow log status.
    The value can be ACTIVE, DOWN, or ERROE.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flow_log": {
    "admin_state": false,
    "created_at": "2019-01-14T11:36:41",
    "description": "update",
    "id": "f49f00f1-0f15-470a-a8c5-4e879e461c8d",
    "log_group_id": "05c4052d-8d14-488f-aa00-19fea5a25fdd",
    "log_store_type": "lts",
    "log_topic_id": "a9d7dee7-37d2-4cba-a208-a016252aaa63",
    "name": "flow-log-update",
    "resource_id": "05c4052d-8d14-488f-aa00-19fea5a25fde",
    "resource_type": "port",
    "status": "DOWN",
    "tenant_id": "b2782e6708b8475c993e6064bc456bf8",
    "traffic_type": "reject",
    "updated_at": "2019-01-14T11:41:36"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
