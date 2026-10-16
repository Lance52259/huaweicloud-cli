# ShowCloudServiceParameters

This API is used to querying Cloud Service Parameters.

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
- Request: `GET /rest/cmdb/v2/cloud-service/params/{{paramName}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --paramName
    required    string    path    Extended parameter name
  --indexNames
    optional    string    query    CloudService indexName
  --pageNo
    optional    integer    query    Current page number
  --pageSize
    optional    integer    query    Page size
  --regionCode
    optional    string    query    Region code
```

## Examples

1. Run `hcloud ManageOneOCHCS ShowCloudServiceParameters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowCloudServiceParameters --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "paramName": "value"
  },
  "query": {
    "indexNames": "value",
    "pageNo": 1,
    "pageSize": 1,
    "regionCode": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ShowCloudServiceParameters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currentPage": 1,
  "objList": [
    {
      "cloudServiceId": "A3D29F11A7B23F359C017939A9F2A113",
      "cloudServiceIndexName": "indexName",
      "paramId": "A3D29F11A7B23F359C017939A9F2A112",
      "paramName": "paramName",
      "paramValue": "paramValue",
      "regionCode": "regionCode",
      "regionId": "A3D29F11A7B23F359C017939A9F2A111"
    }
  ],
  "pageSize": 20,
  "totalNum": 1,
  "totalPageNo": 1
}
```

## Common Error Codes

No built-in error code data for this service.
