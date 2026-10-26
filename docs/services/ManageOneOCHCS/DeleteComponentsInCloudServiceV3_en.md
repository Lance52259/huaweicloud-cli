# DeleteComponentsInCloudServiceV3

This API is used to deleting services in cloud service deployment information.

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
- Request: `DELETE /rest/cmdb/v3/cloud-services/{{id}}/micro-services/{{indexNames}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    string    path    Indicates the cloud service ID. Obtain this parameter by calling the interface for querying cloud service information.
  --indexNames
    required    string    path    serivce indexName. Use commas (,) to separate multiple indexNames.
```

## Examples

```bash
hcloud ManageOneOCHCS DeleteComponentsInCloudServiceV3 --cli-profile=profileName --id=value --indexNames=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
