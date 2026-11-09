# UpdateAlarmRulePolicies

This API is used to modify all fields in an alarm rule.

- Service: CES (CES)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/alarms/{{alarm_id}}/policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_id
    required    string    path    **Definition**
    Alarm rule ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **al** and is followed by 24 characters of letters, digits, or a combination of both.
    **Default Value**
    N/A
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
  --policies.[N].period
    required    integer    body    **Definition**
    Metric period, in seconds. For details about the original metric period for each cloud service, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **0**: The alarm is triggered immediately. This value applies only to event scenarios.
    - **1**: original metric period. For example, if the original period of an RDS metric is 60s, the metric data is collected and calculated every 60s.
    - **300**: The metric data is collected and calculated every 5 minutes.
    - **1200**: The metric data is collected and calculated every 20 minutes.
    - **3600**: The metric data is collected and calculated every hour.
    - **14400**: The metric data is collected and calculated every 4 hours.
    - **86400**: The metric data is collected and calculated every day.
    **Default Value**
    N/A
  --policies.[N].dimension_name
    optional    string    body    **Definition**
    Dimension information of a resource. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    This parameter is mandatory. **namespace** and **dimension_name** need to be specified for cloud product-level rules to specify the resources to which the policy applies.
    **Range**
    A maximum of four dimensions are supported. Example: **instance_id** for single-dimension scenarios and **instance_id,disk** for multi-dimension scenarios.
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
  --policies.[N].level
    optional    integer    body    **Definition**
    Alarm severity.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **1**: critical.
    - **2**: major.
    - **3**: minor.
    - **4**: warning.
    **Default Value**
    2
  --policies.[N].namespace
    optional    string    body    **Definition**
    For details about service namespaces, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    This parameter is mandatory. **namespace** and **dimension_name** need to be specified for cloud product-level rules to specify the resources to which the policy applies.
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). 0 to 32 characters.
    **Default Value**
    N/A
  --policies.[N].suppress_duration
    optional    integer    body    **Definition**
    Alarm suppression duration, in seconds. This parameter is used to mitigate frequent alarms.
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
    Data unit.
    **Constraints**
    N/A
    **Range**
    [0,32]
    **Default Value**
    N/A
  --policies.[N].value
    optional    number    body    **Definition**
    Alarm threshold. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    If there is only one threshold, **value** and **alarm_level** are used in pairs. If there are both **hierarchical_value** and **value**, **hierarchical_value** is used.
    **Range**
    **-1.7976931348623157e+108** to **1.7976931348623157e+108**
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES UpdateAlarmRulePolicies/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES UpdateAlarmRulePolicies/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "policies": [
      {
        "comparison_operator": "\u003e=",
        "count": 5,
        "dimension_name": "instance_id,disk",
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
        "level": 0,
        "metric_name": "cpu_util",
        "namespace": "SYS.ECS",
        "period": 0,
        "suppress_duration": 0,
        "type": "string",
        "unit": "%",
        "value": 0
      }
    ]
  },
  "path": {
    "alarm_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES UpdateAlarmRulePolicies/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policies.[N].metric_name
    string    **Definition**
    Metric name of a resource. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It allows 1 to 96 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency.
  policies.[N].extra_info.origin_metric_name
    string    **Definition**
    Original metric name.
    **Range**
    [0,4,096]
  policies.[N].extra_info.metric_prefix
    string    **Definition**
    Metric name prefix.
    **Range**
    [0,4,096]
  policies.[N].extra_info.custom_proc_name
    string    **Definition**
    Name of a process.
    **Range**
    [0,250]
  policies.[N].extra_info.metric_type
    string    **Definition**
    Metric type.
    **Range**
    [0,32]
  policies.[N].period
    integer    **Definition**
    Metric period, in seconds. For details about the original metric period for each cloud service, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value can be:
    - **0**: The alarm is triggered immediately. This value applies only to event alarms.
    - **1**: original metric period. For example, if the original period of an RDS metric is 60s, the metric data is collected and calculated every 60s.
    - **300**: The metric data is collected and calculated every 5 minutes.
    - **1200**: The metric data is collected and calculated every 20 minutes.
    - **3600**: The metric data is collected and calculated every hour.
    - **14400**: The metric data is collected and calculated every 4 hours.
    - **86400**: The metric data is collected and calculated every day.
  policies.[N].filter
    string    **Definition**
    Aggregation method.
    **Range**
    - **average**
    - **variance**
    - **min**: minimum value.
    - **max**: maximum value.
    - **sum**
  policies.[N].comparison_operator
    string    **Definition**
    Threshold symbol.
    **Range**
    The value can be **>**, **<**, **>=**, **<=**, **=**, **!=**, **cycle_decrease**, **cycle_increase**, or **cycle_wave**. **cycle_decrease** indicates the decrease relative to the last period; **cycle_increase** indicates the increase relative to the last period; **cycle_wave** indicates the increase or decrease relative to the last period.
  policies.[N].value
    number    **Definition**
    Alarm threshold. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    **-1.7976931348623157e+108** to **1.7976931348623157e+108**
  policies.[N].hierarchical_value.critical
    number    **Definition**
    Threshold for critical alarms.
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  policies.[N].hierarchical_value.major
    number    **Definition**
    Threshold for major alarms.
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  policies.[N].hierarchical_value.minor
    number    **Definition**
    Threshold for minor alarms.
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  policies.[N].hierarchical_value.info
    number    **Definition**
    Threshold for warnings.
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  policies.[N].unit
    string    **Definition**
    Data unit.
    **Range**
    [0,32]
  policies.[N].type
    string    **Definition**
    Alarm policy type. This parameter has been deprecated.
    **Range**
    N/A
  policies.[N].count
    integer    **Definition**
    Number of times that the alarm triggering conditions are met.
    **Range**
    For event alarms, the value ranges from **1** to **180**. For metric and website alarms, the value can be **1**, **2**, **3**, **4**, **5**, **10**, **15**, **30**, **60**, **90**, **120**, or **180**.
  policies.[N].suppress_duration
    integer    **Definition**
    Alarm suppression duration, in seconds. This parameter is used to mitigate frequent alarms.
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
  policies.[N].level
    integer    **Definition**
    Alarm severity.
    **Range**
    The value can be:
    - **1**: critical.
    - **2**: major.
    - **3**: minor.
    - **4**: warning.
  policies.[N].namespace
    string    **Definition**
    For details about service namespaces, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg). **namespace** and **dimension_name** need to be specified for cloud product-level rules to specify the resources to which the policy applies.
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). 0 to 32 characters.
  policies.[N].dimension_name
    string    **Definition**
    Dimension name of a resource. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    A maximum of four dimensions are supported. Example: **instance_id** for single-dimension scenarios and **instance_id,disk** for multi-dimension scenarios.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policies": [
    {
      "comparison_operator": "\u003e",
      "count": 3,
      "dimension_name": "instance_id",
      "filter": "average",
      "level": 2,
      "metric_name": "disk_device_read_bytes_rate",
      "namespace": "AGT.ECS",
      "period": 1,
      "suppress_duration": 10800,
      "type": "",
      "unit": "byte/s",
      "value": 75
    }
  ]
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
