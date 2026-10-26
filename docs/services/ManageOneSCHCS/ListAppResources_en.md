# ListAppResources

Query resources of an application.(supporting ecs,bms)(Deprecated. Use a new interface:/application/v3.1/applications/{application_id}/resources)

** Service SLA: **

|SLA Item|Definition|
|-----|-----|
|Request Success Rate| >=99%|
|Availability|Tier1|
|Data Consistency|Eventually consistent, inconsistent duration < 1 minute|
|Throughput|0.5 times per second|
|TP50 Request Delay|8000 ms|
|TP99.9 Request Delay|8000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{application_id}}/resources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --application_id
    required    string    path    Indicates the application ID.
  --service_id
    required    string    query    Indicates the service type. For example, all, ecs and bms. There are two special service types, allecs indicates that ECS of all service types are queried, all indicates that ecs and bms are required.
  --filter_agent
    optional    string    query    Indicates the value of a filtering parameter(not_install,installed,installing,uninstalling,install_failed).
  --filter_key
    optional    string    query    Indicates a filtering parameter(display_id, resource_name).
  --filter_value
    optional    string    query    Indicates the value of a filtering parameter.
  --limit
    optional    string    query    Maximum number of items displayed on each page.The value ranges from 1 to 1000.
  --project_id
    optional    string    query    Indicates the value of a resource space.
  --region_id
    optional    string    query    Indicates the region ID.
  --start
    optional    string    query    Start page of the pagination query.The default value is 0.
  --status
    optional    string    query    Indicates the value of a filtering parameter(active,stopped,removed).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListAppResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAppResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "filter_agent": "value",
    "filter_key": "value",
    "filter_value": "value",
    "limit": "value",
    "project_id": "value",
    "region_id": "value",
    "service_id": "value",
    "start": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListAppResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "agent_id": "1b8368c8-3189-5732-8e21-079ccf2a1bc8",
      "agent_status": "installed",
      "cloud_infra_id": "FUSION_CLOUD_cn-global-1",
      "cloud_infra_type": "FUSION_CLOUD",
      "created_time": "2020-04-14T01:11:54Z",
      "display_id": "24e637ad-f459-489a-8a9d-d622765b4ae0",
      "flavor_cpu": "2",
      "flavor_ram": "2048",
      "floating_ip": "@127.0.0.1@",
      "id": "3B3BCB9AA9113E84840459142DF68C3D",
      "native_id": "24e637ad-f459-489a-8a9d-d622765b4ae0",
      "os_type": "Linux",
      "os_version": "EulerOS 2.5 64bit",
      "owner_id": "AA3DBE42420A38128197B49151593A50",
      "power_state": "1",
      "private_ips": "@127.0.0.1@",
      "project_id": "b2b723317f1242c0a375eefc48687383",
      "project_name": "yyappvdc",
      "region_id": "cn-global-1",
      "resource_name": "ecs-chenyanjia-0414-0001",
      "resource_type": "CLOUD_VM",
      "service_id": "ecs",
      "status": "active",
      "vdc_id": "c553789d-58f6-40dd-8f5d-81182a321c76",
      "vdc_name": "APPVDC",
      "vm_state": "active"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
