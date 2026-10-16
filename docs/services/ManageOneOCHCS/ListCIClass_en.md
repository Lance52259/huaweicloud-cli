# ListCIClass

Querying All Resource Types in a Specified Resource Category

**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|5 TPS|
|TP50 request latency|1000 ms|
|TP99.9 request latency|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdb/v1/classes`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --categoryKey
    optional    string    query    Key of the resource category. For details about the key of the preconfigured resource categories, see Resource Northbound Model.
  --pageNo
    optional    integer    query    Page number. The value 1 indicates the first page. The default value is 1.
  --pageSize
    optional    integer    query    Number of records displayed on each page. The default value is 20.
```

## Examples

```bash
hcloud ManageOneOCHCS ListCIClass --cli-profile=profileName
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
      "category": null,
      "description": null,
      "displayName": {
        "en_US": "Base Class",
        "zh_CN": ""
      },
      "icon": null,
      "name": "BaseClass",
      "preset": false,
      "topCategory": "PhysicalDevice"
    }
  ],
  "pageSize": 1,
  "totalNum": 137,
  "totalPageNo": 137
}
```

## Common Error Codes

No built-in error code data for this service.
