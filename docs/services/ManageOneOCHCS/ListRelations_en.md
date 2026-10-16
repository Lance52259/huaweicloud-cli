# ListRelations

Querying All Relationships in a Specified Resource Type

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
- Request: `GET /rest/cmdb/v1/classes/{{className}}/relations`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --className
    required    string    path    Resource type identifier.
  --includeSource
    optional    boolean    query    Whether the source end relationships are included. The default value is false.
  --includeTarget
    optional    boolean    query    Whether the destination end relationships are included. The default value is false.
```

## Examples

```bash
hcloud ManageOneOCHCS ListRelations --cli-profile=profileName --className=value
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
      "cardinality": 2,
      "name": "M_ResourcePoolContainsAzone",
      "preset": true,
      "sourceClassName": "SYS_ResourcePool",
      "sourceRemark": {
        "en_US": "Contains",
        "zh_CN": ""
      },
      "sourceReportAttrName": null,
      "targetClassName": "SYS_Azone",
      "targetRemark": {
        "en_US": "Is contained in",
        "zh_CN": ""
      },
      "targetReportAttrName": null
    },
    {
      "cardinality": 2,
      "name": "M_RoomContainsRack",
      "preset": true,
      "sourceClassName": "SYS_Room",
      "sourceRemark": {
        "en_US": "Contains",
        "zh_CN": ""
      },
      "sourceReportAttrName": null,
      "targetClassName": "SYS_Rack",
      "targetRemark": {
        "en_US": "Is located in",
        "zh_CN": ""
      },
      "targetReportAttrName": null
    }
  ],
  "totalNum": 2
}
```

## Common Error Codes

No built-in error code data for this service.
