# ListTenantTraceToOC

Query tenant operation logs.

|SLA Item|Definition|
|-----|-----|
|Request success rate| ≥ 99%|
|Availability|Tier 2|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|60 times/minute|
|TP50 request latency|200 ms|
|TP99.9 request latency|2000 ms|

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/octrace/v3.0/traces`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --language
    required    string    query    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --limit
    required    string    query    Indicates the number of data records on each page for a pagination query. The value must be an integer ranging from 0 to 1000.
  --code
    optional    string    query    Event status code, for example, 200 or 400.A string of 1 to 4 characters.
  --domain_id
    optional    string    query    Indicates the domain id.
  --domain_name
    optional    string    query    Indicates the domain name.
  --end_time
    optional    integer    query    Start time range of an event operation: end time point in milliseconds. The value ranges from 0 to 9999999999999, and greater than or equal to start time.
  --project_id
    optional    string    query    Indicates the project id.
  --project_name
    optional    string    query    Indicates the project name.
  --request_id
    optional    string    query    Business Request ID.
  --resource_id
    optional    string    query    Indicates the resource ID, for example, the ID of a VM in the ECS service.
  --resource_name
    optional    string    query    Indicates the resource name, for example, the name of a VM in the ECS service.
  --resource_type
    optional    string    query    Indicates the resource type of the sender, for example, vm or vpn.
  --service_name
    optional    string    query    Indicates the service name of the sender, for example ECS_01.
  --service_type
    optional    string    query    Indicates the abbreviation of the sender, for example, VPC or ECS.
  --sort_dir
    optional    string    query    Indicates the sorting criterion. The value can be asc (ascending order) or desc (descending order).
  --sort_key
    optional    string    query    Indicates the sorting field, which can be trace_name, resource_name, trace_level, trace_result, user_name, start_time, resource_type, source_ip, resource_type, or service_type.
  --source_ip
    optional    string    query    Indicates the client IP address.
  --start
    optional    string    query    Indicates the start data index of a pagination query.
  --start_time
    optional    integer    query    Start time range of an event operation: start time point in milliseconds. The value ranges from 0 to 9999999999999.
  --trace_id
    optional    string    query    Operation log Id.
  --trace_name
    optional    string    query    Indicates the event name (English), for example, startServer or shutDown.
  --trace_rating
    optional    string    query    Indicates the event level, which can be message, normal, warning, risk, high_risk.
  --trace_result
    optional    string    query    Indicates the event result, which can be successed, failed, and doing.
  --trackerName
    optional    string    query    The default value of trackerName is system. When OCC logs are recorded, this parameter value is occsystem. No checksum constraint is required for this parameter.
  --user_id
    optional    string    query    Indicates the current user id.
  --user_name
    optional    string    query    Indicates the current user name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListTenantTraceToOC --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListTenantTraceToOC --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "code": "value",
    "domain_id": "value",
    "domain_name": "value",
    "end_time": 1,
    "language": "value",
    "limit": "value",
    "project_id": "value",
    "project_name": "value",
    "request_id": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_type": "value",
    "service_name": "value",
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "source_ip": "value",
    "start": "value",
    "start_time": 1,
    "trace_id": "value",
    "trace_name": "value",
    "trace_rating": "value",
    "trace_result": "value",
    "trackerName": "value",
    "user_id": "value",
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListTenantTraceToOC --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "traces": [
    {
      "api_version": "1.0.0",
      "code": "200",
      "domain_id": "0153585544514adaa038d661bb53dd7d",
      "domain_name": "",
      "end_time": "1453720185798",
      "project_id": "c01219bcef0d40b68611750274da6e08",
      "project_name": "",
      "request": "",
      "request_id": "RouteID-mologinagentwebsite-8-0-180421154901-82",
      "resource_id": "71ce673175024d0495664e525e52bac0",
      "resource_name": "test",
      "resource_type": "VM",
      "response": "",
      "service_type": "ECS",
      "source_ip": "192.168.2.206",
      "time": "1453720185716",
      "trace_ message": "",
      "trace_id": "0153585544514adaa038d661bb53dd7a",
      "trace_name": "",
      "trace_rating": "",
      "trace_result": "successed",
      "trace_type": "",
      "user": "",
      "user_id": "1992c1df9ad6412e9c833032cd70ca8f",
      "user_name": ""
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
