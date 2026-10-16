# ListDeviceChanges

This API is used to query physical device modification records.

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
- Request: `GET /rest/cmdb/v2/changes/device`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --objType
    required    string    query    Indicates the resource type.
  --dateTime
    optional    integer    query    Indicates the operation timestamp. Start time. The default value is 0.
  --pageNo
    optional    integer    query    Indicates the page number. The default value is 1.
  --pageSize
    optional    integer    query    Indicates the page size. The default value is 20 and the maximum value is 100.
```

## Examples

1. Run `hcloud ManageOneOCHCS ListDeviceChanges --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListDeviceChanges --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud ManageOneOCHCS ListDeviceChanges --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "objList": [
    {
      "dateTime": 15541009164512,
      "id": "173F7B48C4C14E709ACC086B39073506",
      "objId": null,
      "objType": "SYS_X86Server",
      "operation": "cmdb.instance.add"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
