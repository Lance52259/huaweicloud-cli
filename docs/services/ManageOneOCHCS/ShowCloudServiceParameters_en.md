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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowCloudServiceParameters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowCloudServiceParameters --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowCloudServiceParameters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
