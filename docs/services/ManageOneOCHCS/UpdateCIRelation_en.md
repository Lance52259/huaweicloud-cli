# UpdateCIRelation

When creating a relationship between two resource types, make sure that the two resource types belong to the same category.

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
- Request: `PUT /rest/cmdb/v1/relations`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --cardinality
    required    integer    body    Cardinality type, for example, 1{1:1},2{1:N},3{M:1}:4{M:N}.
  --name
    required    string    body    Relationship type ID. The value contains a maximum of 60 characters. Only digits, letters, and underscores (_) are allowed. The value must start with a letter or underscore (_).
  --sourceClassName
    required    string    body    Resource type ID at the source end.
  --sourceRemark.en_US
    required    string    body    English information.
  --sourceRemark.zh_CN
    required    string    body    Chinese information.
  --targetClassName
    required    string    body    Resource type ID at the destination end.
  --targetRemark.en_US
    required    string    body    English information.
  --targetRemark.zh_CN
    required    string    body    Chinese information.
  --preset
    optional    boolean    body    Whether the resource relationship is a preset one. This parameter is not required during resource relationship creation.
  --sourceReportAttrName
    optional    string    body    Field name used for the source end to report relationships. The value contains a maximum of 60 characters. Only digits, letters, and underscores (_) are allowed. It must start with a letter or underscore (_).
  --targetReportAttrName
    optional    string    body    Field name used for the destination end to report relationships. The value contains a maximum of 60 characters. Only digits, letters, and underscores (_) are allowed. It must start with a letter or underscore (_).
  --type
    optional    string    body    Used to describe the relationship type
```

## Examples

1. Run `hcloud ManageOneOCHCS UpdateCIRelation --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS UpdateCIRelation --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cardinality": 1,
    "name": "value",
    "preset": true,
    "sourceClassName": "value",
    "sourceRemark": {
      "en_US": "value",
      "zh_CN": "value"
    },
    "sourceReportAttrName": "value",
    "targetClassName": "value",
    "targetRemark": {
      "en_US": "value",
      "zh_CN": "value"
    },
    "targetReportAttrName": "value",
    "type": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS UpdateCIRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
