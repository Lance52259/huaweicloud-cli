# SaveTenantTrace

This API is used to record operation logs and is called by other services. A token is required for the calling of this API.
|SLA Item|Definition|
|-----|-----|
|Request success rate| ≥ 99%|
|Availability|Tier 2|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|34 times/minute|
|TP50 request latency|200 ms|
|TP99.9 request latency|2000 ms|

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /v1.0/{{projectId}}/{{trackerName}}/trace`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --projectId
    required    string    path    Project ID. The value is fixed to system for management services. A string of 1 to 64 characters.
  --trackerName
    required    string    path    The default value of trackerName is system. When OCC logs are recorded, this parameter value is occsystem. No checksum constraint is required for this parameter.
  --[N].api_version
    optional    string    body    API version of the sender.A string of 0 to 64 characters that contain digits, letters, and hyphens (-), and point(.), and underscores (_)
  --[N].code
    optional    integer    body    Event status code, for example, 200 or 400. A positive integer under 10000.
  --[N].end_time
    optional    integer    body    End time of an event operation in milliseconds, greater than or equal to 0, and greater than or equal to start time.
  --[N].extension_info
    optional    string    body    This is an extended attribute. The value is a JSON character string containing vdc_name and azone_name. The length ranges from 0 to 65535..
  --[N].invoke_trace_id
    optional    string    body    Call Chain ID. A string of 0 to 2048 characters.
  --[N].location_info
    optional    string    body    Positioning information of operational dimension side. A string of 0 to 65535 characters.
  --[N].log_type
    optional    string    body    log type(tenant:tenant log,secure:secure log,system:system log,operation:operation log).
  --[N].message
    optional    string    body    Event details (English).A string of 0 to 65535 characters.
  --[N].request
    optional    string    body    Event request content. A string of 0 to 65535 characters. The current setting is empty.
  --[N].request_id
    optional    string    body    Business RequestId. A string of 0 to 2048 characters.
  --[N].resource_id
    optional    string    body    Resource ID, for example, the ID of a VM in the ECS service.A string of 0 to 512 characters.
  --[N].resource_name
    optional    string    body    Resource name, for example, the name of a VM in the ECS service.A string of 0 to 512 characters.
  --[N].resource_name_cn
    optional    string    body    Resource name, for example, the name of a VM in the ECS service.A string of 0 to 512 characters.
  --[N].resource_type
    optional    string    body    Resource type of the sender, for example, vm or vpn.A string of 0 to 64 characters.
  --[N].response
    optional    string    body    Event response content. A string of 0 to 65535 characters.
  --[N].service_name
    optional    string    body    Name of the sender, for example, ECS_01 string of 0 to 64 characters.
  --[N].service_type
    optional    string    body    Abbreviation of the sender, for example, VPC or ECS.A string of 1 to 64 characters.
  --[N].source_ip
    optional    string    body    Client IP address.A string of 0 to 128 characters.
  --[N].time
    optional    integer    body    Start time of an event operation in milliseconds, greater than or equal to 0.
  --[N].trace_message_cn
    optional    string    body    Event details (Chinese).A string of 0 to 65535 characters.
  --[N].trace_name
    optional    string    body    Event name (English), for example, startServer or shutDown.A string of 1 to 128 characters.
  --[N].trace_name_cn
    optional    string    body    Event name (Chinese), for example, startServer or shutDown.A string of 0 to 64 characters.
  --[N].trace_rating
    optional    string    body    Indicates the event level, which can be message, normal, warning, risk, high_risk.
  --[N].trace_result
    optional    string    body    Indicates the event result, which can be successed, failed, and doing.
  --[N].trace_type
    optional    string    body    Event source type,The value can be these below:
      ConsoleAction: identifies requests sent from the console, which are considered as page operations.
      ApiCall: identifies requests sent from external API gateways, which are considered as OpenAPI calling.
      SystemAction: identifies the resource changes generated in the system instead of tenants' requests. For example, AS periodically calls ECS to create VMs.
  --[N].user
    optional    string    body    Details of the user who initiates the request. The value is a JSON character string that contains the name, ID, and domain information. The domain information is also a JSON character string that contains the name and ID. The length ranges from 0 to 2048 characters..
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS SaveTenantTrace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS SaveTenantTrace --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_version": "value",
    "code": 1,
    "end_time": 1,
    "extension_info": "value",
    "invoke_trace_id": "value",
    "location_info": "value",
    "log_type": "value",
    "message": "value",
    "request": "value",
    "request_id": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_name_cn": "value",
    "resource_type": "value",
    "response": "value",
    "service_name": "value",
    "service_type": "value",
    "source_ip": "value",
    "time": 1,
    "trace_message_cn": "value",
    "trace_name": "value",
    "trace_name_cn": "value",
    "trace_rating": "value",
    "trace_result": "value",
    "trace_type": "value",
    "user": "value"
  },
  "path": {
    "projectId": "value",
    "trackerName": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS SaveTenantTrace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "traceId": [
    "0153585544514adaa038d661bb53dd7a",
    "0153585544514adaa038d661bb53dd7a"
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
