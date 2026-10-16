# UpdateCIClass

A created resource type must belong to a non-top-level resource category.

**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|30 times/minute|
|TP50 request latency|3500 ms|
|TP99.9 request latency|7000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/cmdb/v1/classes`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --category
    required    string    body    Key of the resource category to which a resource belongs.
  --displayName.en_US
    required    string    body    English information.
  --displayName.zh_CN
    required    string    body    Chinese information.
  --name
    required    string    body    Resource type ID, which contains a maximum of 32 characters,Cannot start with a digit.
  --attrs.[N].decimalDigit
    optional    integer    body    Number of decimal places. This parameter is valid when the attribute type is float or double. The value range is [0, 5]. The default value is 0.
  --attrs.[N].defaultValue
    optional    string    body    Default attribute value. The maximum length is 100 characters.
  --attrs.[N].dimensionType
    optional    string    body    Analysis dimension. It is used for resource analysis. The default value is null and the value cannot exceed 64 characters.
  --attrs.[N].displayName.en_US
    optional    string    body    English information.
  --attrs.[N].displayName.zh_CN
    optional    string    body    Chinese information.
  --attrs.[N].enumInfo.[N].category
    optional    string    body    Category of enumerated values. The default value is null and the value contains a maximum of 64 characters.
  --attrs.[N].enumInfo.[N].en_US
    optional    string    body    English description of an enumerated value. The value contains a maximum of 128 characters.
  --attrs.[N].enumInfo.[N].value
    optional    string    body    Enumerated value. The value contains a maximum of 64 characters.
  --attrs.[N].enumInfo.[N].zh_CN
    optional    string    body    Chinese description of an enumerated value. The value contains a maximum of 128 characters.
  --attrs.[N].length
    optional    integer    body    Attribute length. This parameter is valid only when the attribute type is string. The default value is 0.
  --attrs.[N].maxValue
    optional    string    body    Maximum value. This parameter is valid when the attribute type is float, double, int, or long.
  --attrs.[N].minValue
    optional    string    body    Minimum value. This parameter is valid when the attribute type is float, double, int, or long.
  --attrs.[N].name
    optional    string    body    Attribute name.  The name contains a maximum of 30 characters. Only digits, letters, and underscores (_) are allowed. It must start with a letter or underscore (_).
  --attrs.[N].preset
    optional    boolean    body    Whether an attribute is a preset attribute.
  --attrs.[N].regExpress
    optional    string    body    Regular expression(Preserved Field, Unsupported Currently) used to verify attribute values. This parameter is valid when the attribute type is string.
  --attrs.[N].type
    optional    string    body    Attribute type. The value can be int, string, float, boolean, long, or double.
  --attrs.[N].unique
    optional    boolean    body    Whether an attribute value is unique. The default value is false.
  --attrs.[N].unit
    optional    string    body    Attribute unit.
  --attrs.[N].writeable
    optional    boolean    body    Whether an attribute value can be modified. The default value is false.
  --description.en_US
    optional    string    body    English information.
  --description.zh_CN
    optional    string    body    Chinese information.
  --icon
    optional    string    body    SVG icon of the resource type. The value contains a maximum of 8000 characters.
  --preset
    optional    boolean    body    Whether the resource type is a preset one. This parameter is not required during resource type creation.
  --showModel
    optional    boolean    body    Whether the resource type supports display.
  --supportPerformance
    optional    boolean    body    Whether performance metrics are provided for this resource type.
  --topCategory
    optional    string    body    Key of the resource top category to which a resource belongs.
```

## Examples

1. Run `hcloud ManageOneOCHCS UpdateCIClass --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS UpdateCIClass --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "attrs": [
      {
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
      }
    ],
    "category": "value",
    "description": {
      "en_US": "value",
      "zh_CN": "value"
    },
    "displayName": {
      "en_US": "value",
      "zh_CN": "value"
    },
    "icon": "value",
    "name": "value",
    "preset": true,
    "showModel": true,
    "supportPerformance": true,
    "topCategory": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS UpdateCIClass --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
