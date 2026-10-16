# ListAlarmRulePolicies

This API is used to query alarm policies by alarm rule ID.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/alarms/{{alarm_id}}/policies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_id
    required    string    path    **Definition**
    Alarm rule ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **al** and is followed by 22 characters that may include letters, digits, or a combination of both. The value can contain a total of 24 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    1-100
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Pagination offset.
    **Constraints**
    N/A
    **Range**
    0-10000
    **Default Value**
    0
```

## Examples

```bash
hcloud CES ListAlarmRulePolicies/v2 --cli-profile=profileName --project_id=value --alarm_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
    Interval (seconds) for checking whether the alarm rule conditions are met.
    **Range**
    The value can be:
    - **0**: default value. This value can be used for event alarms.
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
    For details about service namespaces, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). 0 to 32 characters.
  policies.[N].dimension_name
    string    **Definition**
    Dimension name of a resource. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value must start with a letter. Each dimension allows a maximum of 32 characters and can only contain digits, letters, underscores (_), and hyphens (-). Multiple dimensions are separated by commas (,). A maximum of four dimensions are supported. Example: **instance_id** for single-dimension scenarios and **instance_id,disk** for multi-dimension scenarios.
  count
    integer    **Definition**
    Total number of policies in an alarm rule.
    **Range**
    0-100
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 10,
  "policies": [
    {
      "comparison_operator": "\u003e",
      "count": 3,
      "dimension_name": "instance_id",
      "extra_info": {},
      "filter": "average",
      "hierarchical_value": {
        "critical": 1
      },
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
### Error response example (HTTP 404)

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
