# RegisterIndicators

Register the performance model.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/performance/v2/classes/{{className}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --className
    required    string    path    Identifies the resource type. IDs of cloud services start with CLOUD_. IDs of physical resources start with SYS_. Only uppercase letters and underscores (_) are supported. The models for adding resources and registering resources must be consistent. For details about the extension of original resource types, see the resource type column in the unified performance indicator model table. (The latest table released prevails.)
  --extraCondition.name
    optional    string    body    Indicates the filter resource field.
  --extraCondition.value.[N]
    optional    array<string>    body    Indicates the filter value.
  --extraParam.classNameEN
    optional    string    body    Indicates resource type in English, which is used for advanced cloud services.
  --extraParam.classNameZH
    optional    string    body    Indicates resource type in Chinese, which is used for advanced cloud services.
  --extraParam.cmdbType
    optional    string    body    cmdb name
  --indicators.[N].alarms.[N].alarmGroupId
    optional    string    body    Alarm Group.
  --indicators.[N].alarms.[N].alarmId
    optional    string    body    Alarm ID.
  --indicators.[N].alarms.[N].alarmSeverity
    optional    string    body    Alarm level.
  --indicators.[N].alarms.[N].clearExpression
    optional    string    body    Alarm clear condition.
  --indicators.[N].alarms.[N].clearTimes
    optional    integer    body    Alarm clear times.
  --indicators.[N].alarms.[N].trigExpression
    optional    string    body    Alarm trgger condition.
  --indicators.[N].alarms.[N].trigTimes
    optional    integer    body    Alarm trgger times.
  --indicators.[N].dataType
    optional    string    body    Data type.
  --indicators.[N].dataUnit
    optional    string    body    Data unit.
  --indicators.[N].description.enUs
    optional    string    body    English description of an indicator.
  --indicators.[N].description.zhCn
    optional    string    body    Chinese description of an indicator.
  --indicators.[N].displayName.enUs
    optional    string    body    English description of an indicator.
  --indicators.[N].displayName.zhCn
    optional    string    body    Chinese description of an indicator.
  --indicators.[N].id
    optional    integer    body    the id of the indicator.
  --indicators.[N].impactDesc.enUs
    optional    string    body    Availability metrics (English)
  --indicators.[N].impactDesc.zhCn
    optional    string    body    Availability metrics (Chinese)
  --indicators.[N].indicatorGroupId
    optional    integer    body    the group id of the indicator.
  --indicators.[N].isHidden
    optional    boolean    body    Whether the metric is hidden in the report.
  --indicators.[N].isKeyMetric
    optional    boolean    body    Indicator if is key metric.
  --indicators.[N].isSLI
    optional    boolean    body    Indicates whether it is an availability metric
  --indicators.[N].isSupportAlarm
    optional    boolean    body    Indicator if is support alarm.
  --indicators.[N].name
    optional    string    body    Indicator name.
  --indicators.[N].valet
    optional    string    body    Category of availability metrics. The options are capacity, availability, latency, error, and ticket.
  --namespace
    optional    string    body    Indicates the namespace.
  --resourceCondition
    optional    string    body    Indicates the filter criteria expansion capability.
  --system.alias
    optional    string    body    Network element name.
  --system.ipaddress
    optional    string    body    IP address.
  --system.name
    optional    string    body    Network element unique identifier.
  --system.product_name
    optional    string    body    Product name.
  --system.product_patch_version.[N]
    optional    array<string>    body    Patch version.
  --system.product_version
    optional    string    body    Product version.
  --system.sub_system_infos.[N].alias
    optional    string    body    Sub Network element name.
  --system.sub_system_infos.[N].ipaddress
    optional    string    body    Sub Network IP address.
  --system.sub_system_infos.[N].name
    optional    string    body    Sub Network element unique identifier.
  --system.sub_system_infos.[N].product_name
    optional    string    body    Sub product name.
  --system.sub_system_infos.[N].product_patch_version.[N]
    optional    array<string>    body    Sub patch version.
  --system.sub_system_infos.[N].product_version
    optional    string    body    Sub product version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS RegisterIndicators --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RegisterIndicators --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "extraCondition": {
      "name": "value",
      "value": [
        {}
      ]
    },
    "extraParam": {
      "classNameEN": "value",
      "classNameZH": "value",
      "cmdbType": "value"
    },
    "indicators": [
      {
        "alarms": [
          {
            "alarmGroupId": "value",
            "alarmId": "value",
            "alarmSeverity": "value",
            "clearExpression": "value",
            "clearTimes": 1,
            "trigExpression": "value",
            "trigTimes": 1
          }
        ],
        "dataType": "value",
        "dataUnit": "value",
        "description": {
          "enUs": "value",
          "zhCn": "value"
        },
        "displayName": {
          "enUs": "value",
          "zhCn": "value"
        },
        "id": 1,
        "impactDesc": {
          "enUs": "value",
          "zhCn": "value"
        },
        "indicatorGroupId": 1,
        "isHidden": true,
        "isKeyMetric": true,
        "isSLI": true,
        "isSupportAlarm": true,
        "name": "value",
        "valet": "value"
      }
    ],
    "namespace": "value",
    "resourceCondition": "value",
    "system": {
      "alias": "value",
      "ipaddress": "value",
      "name": "value",
      "product_name": "value",
      "product_patch_version": [
        {}
      ],
      "product_version": "value",
      "sub_system_infos": [
        {
          "alias": "value",
          "ipaddress": "value",
          "name": "value",
          "product_name": "value",
          "product_patch_version": [
            {}
          ],
          "product_version": "value"
        }
      ]
    }
  },
  "path": {
    "className": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS RegisterIndicators --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errorMsg": ""
}
```

## Common Error Codes

No built-in error code data for this service.
