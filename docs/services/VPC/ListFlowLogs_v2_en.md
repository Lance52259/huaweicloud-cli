# ListFlowLogs

This API is used to query all VPC flow logs of the tenant submitting the request. The VPC flow logs are filtered based on the filtering condition.

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v1/{{project_id}}/fl/flow_logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    string    query    VPC flow log description
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --id
    optional    string    query    Unique identifier of a VPC flow log
  --limit
    optional    string    query    Number of records displayed on each page.
    Value range: a positive integer
  --log_group_id
    optional    string    query    Log group ID
    Obtain the log group ID from the Log Tank Service (LTS). For details, see the Log Tank Service User Guide.
  --log_store_type
    optional    string    query    Storage type of the flow log.
    Value range:
        lts: The storage type is LTS.
  --log_topic_id
    optional    string    query    Log topic ID
    Obtain the log topic ID from the Log Tank Service (LTS). For details, see the Log Tank Service User Guide.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    string    query    VPC flow log name
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --resource_id
    optional    string    query    Unique ID of the resource.
  --resource_type
    optional    string    query    Type of resource on which to create a VPC flow log.
    The value can be Port, Network, or VPC 3.
    Constraints: If resource_type is set to Port, the port must belong to a C3, S3, or M3 VM.
  --status
    optional    string    query    Status of the flow log.
    Value range:
        ACTIVE：Enable
        DOWN：Disable
        ERROR：Abnormal failure
  --tenant_id
    optional    string    query    Project ID
  --traffic_type
    optional    string    query    Type of traffic to log.
    Value range:
        all: Both accepted and rejected traffic of the specified resource will be logged.
        accept: Only accepted inbound and outbound traffic of the specified resource will be logged.
        reject: Only rejected inbound and outbound traffic of the specified resource will be logged.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListFlowLogs/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListFlowLogs/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": "value",
    "id": "value",
    "limit": "value",
    "log_group_id": "value",
    "log_store_type": "value",
    "log_topic_id": "value",
    "marker": "value",
    "name": "value",
    "resource_id": "value",
    "resource_type": "value",
    "status": "value",
    "tenant_id": "value",
    "traffic_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListFlowLogs/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flow_logs.[N].id
    string    Unique identifier of a VPC flow log
  flow_logs.[N].name
    string    VPC flow log name
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  flow_logs.[N].tenant_id
    string    Project ID
  flow_logs.[N].description
    string    VPC flow log description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  flow_logs.[N].resource_type
    string    Type of resource on which to create a VPC flow log.
    The value can be Port, Network, or VPC.
    Constraints: If resource_type is set to Port, the port must belong to a C3, S3, or M3 VM.
  flow_logs.[N].resource_id
    string    Unique ID of the resource.
  flow_logs.[N].traffic_type
    string    Type of traffic to log.
    The value can be:
        all: Both accepted and rejected traffic of the specified resource will be logged.
        accept: Only accepted inbound and outbound traffic of the specified resource will be logged.
        reject: Only rejected inbound and outbound traffic of the specified resource will be logged.
  flow_logs.[N].log_group_id
    string    Log group ID
    Obtain the log group ID from the Log Tank Service (LTS). For details, see the Log Tank Service User Guide.
  flow_logs.[N].log_topic_id
    string    Log topic ID
    Obtain the log topic ID from the Log Tank Service (LTS). For details, see the Log Tank Service User Guide.
  flow_logs.[N].log_store_type
    string    Storage type of the flow log.
    Value range:
        lts: The storage type is LTS.
  flow_logs.[N].created_at
    string    Time when the resource is created.
  flow_logs.[N].updated_at
    string    Time when the resource was last updated
  flow_logs.[N].admin_state
    boolean    Whether to enable VPC flow log.
    If the value is true, the VPC flow log is enabled. If the value is false, the VPC flow log is disabled.
  flow_logs.[N].status
    string    VPC flow log status.
    The value can be ACTIVE, DOWN, or ERROE.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flow_logs": [
    {
      "admin_state": true,
      "created_at": "2019-01-14T11:03:02",
      "description": "just a test",
      "id": "35868d55-443e-4d5c-90a4-ac618dc45c1a",
      "log_group_id": "05c4052d-8d14-488f-aa00-19fea5a25fff",
      "log_store_type": "lts",
      "log_topic_id": "a9d7dee7-37d2-4cba-a208-a016252aaa63",
      "name": "flow",
      "resource_id": "05c4052d-8d14-488f-aa00-19fea5a25fde",
      "resource_type": "port",
      "status": "ACTIVE",
      "tenant_id": "b2782e6708b8475c993e6064bc456bf8",
      "traffic_type": "reject",
      "updated_at": "2019-01-14T11:03:02"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
