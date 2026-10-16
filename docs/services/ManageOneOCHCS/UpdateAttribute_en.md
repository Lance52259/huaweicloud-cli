# UpdateAttribute

Creating an Attribute in a Specified Resource Type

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
- Request: `PUT /rest/cmdb/v1/classes/{{className}}/attrs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --className
    required    string    path    Resource type identifier.
  --displayName.en_US
    required    string    body    English information.
  --displayName.zh_CN
    required    string    body    Chinese information.
  --name
    required    string    body    Attribute name.  The name contains a maximum of 30 characters. Only digits, letters, and underscores (_) are allowed. It must start with a letter or underscore (_).
  --type
    required    string    body    Attribute type. The value can be int, string, float, boolean, long, or double.
  --decimalDigit
    optional    integer    body    Number of decimal places. This parameter is valid when the attribute type is float or double. The value range is [0, 5]. The default value is 0.
  --defaultValue
    optional    string    body    Default attribute value. The maximum length is 100 characters.
  --dimensionType
    optional    string    body    Analysis dimension. It is used for resource analysis. The default value is null and the value cannot exceed 64 characters.
  --enumInfo.[N].category
    optional    string    body    Category of enumerated values. The default value is null and the value contains a maximum of 64 characters.
  --enumInfo.[N].en_US
    optional    string    body    English description of an enumerated value. The value contains a maximum of 128 characters.
  --enumInfo.[N].value
    optional    string    body    Enumerated value. The value contains a maximum of 64 characters.
  --enumInfo.[N].zh_CN
    optional    string    body    Chinese description of an enumerated value. The value contains a maximum of 128 characters.
  --length
    optional    integer    body    Attribute length. This parameter is valid only when the attribute type is string. The default value is 0.
  --maxValue
    optional    string    body    Maximum value. This parameter is valid when the attribute type is float, double, int, or long.
  --minValue
    optional    string    body    Minimum value. This parameter is valid when the attribute type is float, double, int, or long.
  --preset
    optional    boolean    body    Whether an attribute is a preset attribute.
  --regExpress
    optional    string    body    Regular expression(Preserved Field, Unsupported Currently) used to verify attribute values. This parameter is valid when the attribute type is string.
  --unique
    optional    boolean    body    Whether an attribute value is unique. The default value is false.
  --unit
    optional    string    body    Attribute unit.
  --writeable
    optional    boolean    body    Whether an attribute value can be modified. The default value is false.
```

## Examples

1. Run `hcloud ManageOneOCHCS UpdateAttribute --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS UpdateAttribute --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "decimalDigit": 1,
    "defaultValue": "value",
    "dimensionType": "value",
    "displayName": {
      "en_US": "value",
      "zh_CN": "value"
    },
    "enumInfo": [
      {
        "category": "value",
        "en_US": "value",
        "value": "value",
        "zh_CN": "value"
      }
    ],
    "length": 1,
    "maxValue": "value",
    "minValue": "value",
    "name": "value",
    "preset": true,
    "regExpress": "value",
    "type": "value",
    "unique": true,
    "unit": "value",
    "writeable": true
  },
  "path": {
    "className": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS UpdateAttribute --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
