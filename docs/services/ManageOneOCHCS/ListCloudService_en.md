# ListCloudService

Querying Cloud Service Deployment Information List by Filters.

**Interface SLA:**
Note: If the total number of cloud service deployment information instances exceeds 100, frequently calling the API for querying cloud service deployment information will fail.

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
- Request: `GET /rest/cmdb/v2/cloud-services`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --indexName
    optional    string    query    Indicates the cloud service index.
  --name
    optional    string    query    Indicates the cloud service name.
  --nodeId
    optional    string    query    Indicates the deployment node ID. Obtain this parameter by calling the interface for querying the node information.
  --regionId
    optional    string    query    Indicates the region ID. Obtain this parameter by calling the interface for querying region information.
  --version
    optional    string    query    Indicates the cloud service version.
```

## Examples

1. Run `hcloud ManageOneOCHCS ListCloudService --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListCloudService --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "indexName": "value",
    "name": "value",
    "nodeId": "value",
    "regionId": "value",
    "version": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListCloudService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "historyVersionList": [
      "6.3.1"
    ],
    "id": "C726DF8E2E8446FDA17D6D3B7C495DFF",
    "indexName": "ECS",
    "name": "ECS",
    "regionId": "011DCE6E38733FD39D4FA0758CD50D17",
    "version": "6.5.0"
  }
]
```

## Common Error Codes

No built-in error code data for this service.
