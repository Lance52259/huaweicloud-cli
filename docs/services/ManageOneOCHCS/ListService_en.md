# ListService

Querying Services in Cloud Service Deployment Information.

**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|10 TPS|
|TP50 request latency|1000 ms|
|TP99.9 request latency|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdb/v3/cloud-services/{{id}}/services/{{indexNames}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    string    path    Indicates the cloud service ID. Obtain this parameter by calling the interface for querying cloud service information.
  --indexNames
    required    string    path    Indicates the serivce indexName. Use commas (,) to separate multiple indexNames.
  --regionId
    optional    string    query    Indicates the region ID. Obtain this parameter by calling the interface for querying region information.
```

## Examples

```bash
hcloud ManageOneOCHCS ListService --cli-profile=profileName --id=value --indexNames=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "extendInfos": [
      {
        "key": "scale",
        "value": "30000VM"
      },
      {
        "key": "mainUri",
        "value": "xxxxx"
      }
    ],
    "id": "C726DF8E2E8446FDA17D6D3B7C495DFF",
    "indexName": "ECS_UI",
    "name": "ECS_UI_cn-region-1",
    "regionId": "011DCE6E38733FD39D4FA0758CD50D17",
    "version": "8.0.3"
  },
  {
    "extendInfos": [
      {
        "key": "scale",
        "value": "30000VM"
      },
      {
        "key": "mainUri",
        "value": "xxxxx"
      }
    ],
    "id": "DDDDDF8E2E8446FDA17D6D3B7C495DBB",
    "indexName": "API_COM",
    "name": "API_COM_cn-region-1",
    "regionId": "011DCE6E38733FD39D4FA0758CD50D17",
    "version": "8.0.3"
  }
]
```

## Common Error Codes

No built-in error code data for this service.
