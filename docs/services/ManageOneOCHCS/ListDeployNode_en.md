# ListDeployNode

This API is used to query node information list by filters.

**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|10 TPS|
|TP50 request latency|500 ms|
|TP99.9 request latency|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdb/v2/deploy-nodes`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --idList
    optional    string    query    Indicates the deployment node ID. Use commas (,) to separate multiple IDs.
  --name
    optional    string    query    Indicates the node name.
  --pageNo
    optional    string    query    Page number. If the value of pageSize has been set, the value of pageNo cannot be empty.
  --pageSize
    optional    string    query    Page size. The maximum value is 100. If the value of pageNo has been set, the value of pageSize cannot be empty.
  --regionId
    optional    string    query    Indicates the region ID. Obtain this parameter by calling the interface for querying region information.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListDeployNode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListDeployNode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "idList": "value",
    "name": "value",
    "pageNo": "value",
    "pageSize": "value",
    "regionId": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListDeployNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "floatIpAddressess": [
      {
        "cloudServiceIndex": "DMK",
        "fixedIp": "192.168.0.0",
        "floatIp": "192.168.0.0"
      }
    ],
    "id": "C726DF8E2E8446FDA17D6D3B7C495DFF",
    "ipAddressess": [
      {
        "floatIp": "192.168.0.0",
        "gateway": "192.168.0.0",
        "ip": "192.168.0.0",
        "netMask": "255.255.0.0",
        "netPlane": "DMZ"
      }
    ],
    "name": "ECS",
    "regionId": "011DCE6E38733FD39D4FA0758CD50D17"
  }
]
```

## Common Error Codes

No built-in error code data for this service.
