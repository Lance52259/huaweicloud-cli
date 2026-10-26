# ListCustomChanges

This API is used to query modification records of the user extended resource type.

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
- Request: `GET /rest/cmdb/v2/changes/custom`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --objType
    required    string    query    Extended resource type, which is user-defined and non-basic, for example, high-level resources.
  --dateTime
    optional    integer    query    Indicates the operation timestamp. Start time. The default value is 0.
  --pageNo
    optional    integer    query    Indicates the page number. The default value is 1.
  --pageSize
    optional    integer    query    Indicates the page size. The default value is 20 and the maximum value is 100.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListCustomChanges --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListCustomChanges --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "dateTime": 1,
    "objType": "value",
    "pageNo": 1,
    "pageSize": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListCustomChanges --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "objList": [
    {
      "dateTime": 15541009164512,
      "id": "173F7B48C4C14E709ACC086B39073506",
      "objId": null,
      "objType": "Custom_Type",
      "operation": "cmdb.instance.add"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
