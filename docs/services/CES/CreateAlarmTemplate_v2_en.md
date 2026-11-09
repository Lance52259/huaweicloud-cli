# CreateAlarmTemplate

This API is used to create a custom alarm template.

- Service: CES (CES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/alarm-templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policies.[N].comparison_operator
    required    string    body    **Definition**
    Threshold symbol.
    **Constraints**
    The threshold symbols for metric alarms are >, >=, <, <=, =, !=, cycle_decrease, cycle_increase, and cycle_wave. The threshold symbols for event alarms are >, >=, <, <=, =, and !=.
    **Range**
    The value can be **>**, **<**, **>=**, **<=**, **=**, **!=**, **cycle_decrease**, **cycle_increase**, or **cycle_wave**. **cycle_decrease** indicates the decrease relative to the last period. **cycle_increase** indicates the increase relative to the last period. **cycle_wave** indicates the increase or decrease relative to the last period.
    **Default Value**
    N/A
  --policies.[N].count
    required    integer    body    **Definition**
    Number of times that the alarm triggering conditions are met.
    **Constraints**
    N/A
    **Range**
    For event alarms, the value ranges from **1** to **180**. For metric and website alarms, the value can be **1**, **2**, **3**, **4**, **5**, **10**, **15**, **30**, **60**, **90**, **120**, or **180**.
    **Default Value**
    N/A
  --policies.[N].filter
    required    string    body    **Definition**
    Aggregation method.
    **Constraints**
    When **period** is set to **1** (original value), the **filter** field does not take effect. The default value of **filter** is **average**. The **filter** parameter takes effect only when **period** is greater than **1**.
    **Range**
    - **average**
    - **variance**
    - **min**: minimum value.
    - **max**: maximum value.
    - **sum**
    **Default Value**
    N/A
  --policies.[N].metric_name
    required    string    body    **Definition**
    Metric name of a resource. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It allows 1 to 96 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency.
    **Default Value**
    N/A
  --policies.[N].namespace
    required    string    body    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
    **Default Value**
    N/A
  --policies.[N].period
    required    integer    body    **Definition**
    Interval (seconds) for checking whether the alarm rule conditions are met.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **0**: default value. This value can be used for event alarms.
    - **1**: original metric period. For example, if the original period of an RDS metric is 60s, the metric data is collected and calculated every 60s.
    - **300**: The metric data is collected and calculated every 5 minutes.
    - **1200**: The metric data is collected and calculated every 20 minutes.
    - **3600**: The metric data is collected and calculated every hour.
    - **14400**: The metric data is collected and calculated every 4 hours.
    - **86400**: The metric data is collected and calculated every day.
    **Default Value**
    N/A
  --template_name
    required    string    body    **Definition**
    Alarm template name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters. It must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --is_overwrite
    optional    boolean    body    **Definition**
    Whether to overwrite the existing alarm template with the same name.
    **Constraints**
    N/A
    **Range**
    A boolean value.
    - **true**: Overwrite the alarm template with the same name.
    - **false**: Create an alarm template instead of overwriting the alarm template with the same name. 
    **Default Value**
    false
  --policies.[N].alarm_level
    optional    integer    body    **Definition**
    Alarm severity.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **1**: critical
    - **2**: major
    - **3**: minor
    - **4**: warning
    **Default Value**
    N/A
  --policies.[N].dimension_name
    optional    string    body    **Definition**
    Resource dimension.
    **Constraints**
    The **DimensionName** field of the event alarm template is empty.
    **Range**
    The value must start with a letter. Each dimension allows a maximum of 32 characters and can only contain digits, letters, underscores (_), and hyphens (-). Multiple dimensions are separated by commas (,). A maximum of four dimensions are supported. A maximum of 131 characters are allowed. Example: **instance_id** for single-dimension scenarios and **instance_id,disk** for multi-dimension scenarios.
    **Default Value**
    N/A
  --policies.[N].extra_info.custom_proc_name
    optional    string    body    **Definition**
    Name of a process.
    **Constraints**
    N/A
    **Range**
    [0,250]
    **Default Value**
    N/A
  --policies.[N].extra_info.metric_prefix
    optional    string    body    **Definition**
    Metric name prefix.
    **Constraints**
    N/A
    **Range**
    0 to 4,096 characters
    **Default Value**
    N/A
  --policies.[N].extra_info.metric_type
    optional    string    body    **Definition**
    Metric type.
    **Constraints**
    N/A
    **Range**
    0 to 32 characters
    **Default Value**
    N/A
  --policies.[N].extra_info.origin_metric_name
    optional    string    body    **Definition**
    Original metric name.
    **Constraints**
    N/A
    **Range**
    0 to 4,096 characters
    **Default Value**
    N/A
  --policies.[N].hierarchical_value.critical
    optional    number    body    **Definition**
    Threshold for critical alarms.
    **Constraints**
    N/A
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **Default Value**
    N/A
  --policies.[N].hierarchical_value.info
    optional    number    body    **Definition**
    Threshold for warnings.
    **Constraints**
    N/A
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **Default Value**
    N/A
  --policies.[N].hierarchical_value.major
    optional    number    body    **Definition**
    Threshold for major alarms.
    **Constraints**
    N/A
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **Default Value**
    N/A
  --policies.[N].hierarchical_value.minor
    optional    number    body    **Definition**
    Threshold for minor alarms.
    **Constraints**
    N/A
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **Default Value**
    N/A
  --policies.[N].selected_unit
    optional    string    body    **Definition**
    The unit you selected, which is used for subsequent metric data display and calculation. A maximum of 64 characters are allowed.
    **Constraints**
    N/A
    **Range**
    0 to 64 characters
    **Default Value**
    N/A
  --policies.[N].suppress_duration
    optional    integer    body    **Definition**
    Alarm suppression interval, in seconds.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **0**: An event alarm is not suppressed in the immediate triggering scenario, and is generated only once in the accumulated triggering scenario.
    - **300**: An alarm is generated every 5 minutes once the alarm triggering condition is met.
    - **600**: An alarm is generated every 10 minutes once the alarm triggering condition is met.
    - **900**: An alarm is generated every 15 minutes once the alarm triggering condition is met.
    - **1800**: An alarm is generated every 30 minutes once the alarm triggering condition is met.
    - **3600**: An alarm is generated every 60 minutes once the alarm triggering condition is met.
    - **10800**: An alarm is generated every 3 hours once the alarm triggering condition is met.
    - **21600**: An alarm is generated every 6 hours once the alarm triggering condition is met.
    - **43200**: An alarm is generated every 12 hours once the alarm triggering condition is met.
    - **86400**: An alarm is generated once every day once the alarm triggering condition is met.
    **Default Value**
    N/A
  --policies.[N].type
    optional    string    body    **Definition**
    Alarm policy type. This parameter has been deprecated.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --policies.[N].unit
    optional    string    body    **Definition**
    Data unit. The value can contain a maximum of 32 characters.
    **Constraints**
    N/A
    **Range**
    [0,32]
    **Default Value**
    N/A
  --policies.[N].value
    optional    number    body    **Definition**
    Alarm threshold.
    **Constraints**
    If there is only one threshold, **value** and **alarm_level** are used in pairs. If there are both **hierarchical_value** and **value**, **hierarchical_value** is used.
    **Range**
    N/A
    **Default Value**
    N/A
  --template_description
    optional    string    body    **Definition**
    Alarm template description.
    **Constraints**
    N/A
    **Range**
    [0,256]
    **Default Value**
    An empty string
  --template_type
    optional    integer    body    **Definition**
    Custom alarm template type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **0**: metric type
    - **2**: event type
    **Default Value**
    **0**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES CreateAlarmTemplate/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES CreateAlarmTemplate/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_overwrite": false,
    "policies": [
      {
        "alarm_level": 2,
        "comparison_operator": "\u003e=",
        "count": 5,
        "dimension_name": "instance_id",
        "extra_info": {
          "custom_proc_name": "string",
          "metric_prefix": "string",
          "metric_type": "string",
          "origin_metric_name": "string"
        },
        "filter": "sum",
        "hierarchical_value": {
          "critical": 12,
          "info": 4,
          "major": 10,
          "minor": 8
        },
        "metric_name": "cpu_util",
        "namespace": "SYS.ECS",
        "period": 300,
        "selected_unit": "Byte/s",
        "suppress_duration": 300,
        "type": "string",
        "unit": "bit/s",
        "value": 2
      }
    ],
    "template_description": "hello world",
    "template_name": "my_template",
    "template_type": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES CreateAlarmTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  template_id
    string    **Definition**
    Alarm template ID.
    **Range**
    The value starts with **at** and allows 2 to 64 characters. It can contain letters and digits.
  overwrite_result.success_ids
    string    **Definition**: ID of the template that is overwritten.
    **Range**: 2 to 64 characters
  overwrite_result.failed_ids
    string    **Definition**: ID of the template that is not overwritten.
    **Range**: 2 to 64 characters
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "template_id": "at1628592157541dB1klWgY6"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
