# ShowCIClass

Querying the Specified Resource Type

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
- Request: `GET /rest/cmdb/v1/classes/{{className}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --className
    required    string    path    Resource type ID.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowCIClass --cli-profile=profileName --className=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attrs": [
    {
      "decimalDigit": 0,
      "defaultValue": null,
      "dimensionType": null,
      "displayName": {
        "en_US": "ID",
        "zh_CN": "ID"
      },
      "enumInfo": [],
      "length": 0,
      "mandatory": true,
      "maxValue": null,
      "minValue": null,
      "name": "id",
      "preset": true,
      "regExpress": null,
      "type": "uuid",
      "unique": true,
      "unit": null,
      "writeable": false
    }
  ],
  "category": "PhysicalDevice",
  "description": null,
  "displayName": {
    "en_US": "xxx",
    "zh_CN": "xx"
  },
  "icon": "",
  "name": "test1",
  "preset": false
}
```

## Common Error Codes

No built-in error code data for this service.
