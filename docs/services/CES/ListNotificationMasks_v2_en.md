# ListNotificationMasks

This API is used to query notification masking rules of a specified type in batches. Currently, a maximum of 100 notification masking rules can be queried in batches.

- Service: CES (CES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/notification-masks/batch-query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 1 to 100.
    **Default Value**
    100
  --offset
    optional    integer    query    **Definition**
    Pagination offset.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 0 to 10,000.
    **Default Value**
    0
  --sort_dir
    optional    string    query    **Definition**
    Sorting order, which is used together with **sort_key**.
    **Constraints**
    N/A
    **Range**
    - **DESC**: descending order.
    - **ASC**: ascending order.
    **Default Value**
    N/A
  --sort_key
    optional    string    query    **Definition**
    Sorting keyword, which is used together with **sort_dir**.
    **Constraints**
    The value can be **create_time** or **update_time**.
    **Range**
    - **create_time**: sorting by creation time.
    - **update_time**: sorting by update time.
    **Default Value**
    N/A
  --relation_ids.[N]
    required    array<string>    body    **Definition**
    Association ID, which is an alarm rule ID or alarm policy ID.
    **Constraints**
    N/A
    **Range**
    It allows 1 to 64 characters and can only contain letters, digits, and hyphens (-).
    **Default Value**
    N/A
  --relation_type
    required    string    body    **Definition**
    Method for masking alarm notifications.
    **Constraints**
    N/A
    **Range**
    Enumerated value containing 1 to 32 characters.
    - **ALARM_RULE**: by alarm rule.
    - **RESOURCE**: by resource. Usage: On the **Alarm Masking** page, click **Create Masking Rule** and set **Masked By** to **Resource**.
    - **RESOURCE_POLICY_NOTIFICATION**: by alarm policy. Usage: On the **Alarm Masking** page, click **Create Masking Rule** and set **Masked By** to **Policy**.
    - **EVENT.SYS**: by event. Usage: On the **Alarm Masking** page, click **Create Masking Rule** and set **Masked By** to **Event**.
    - **RESOURCE_POLICY_ALARM**: (discarded and not recommended) by alarm policy.
    - **DEFAULT**: (discarded and not recommended) contains **RESOURCE**, **RESOURCE_POLICY_NOTIFICATION**, and **EVENT.SYS**.
    **Default Value**
    N/A
  --dimensions.[N].name
    optional    string    body    **Definition**
    Dimension of a resource. For example, the dimension of an ECS is **instance_id**. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value starts with a letter and allows 1 to 32 characters. It can contain only letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --dimensions.[N].value
    optional    string    body    **Definition**
    Resource dimension value, which is an instance ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
    **Constraints**
    N/A
    **Range**
    1 to 256 characters
    **Default Value**
    N/A
  --mask_id
    optional    string    body    **Definition**
    (Optional) Masking rule ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **nm** and is followed by up to 62 characters of letters, digits, or a combination of both.
    **Default Value**
    N/A
  --mask_name
    optional    string    body    **Definition**
    (Optional) Masking rule name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters. It can only contain letters, digits, hyphens (-), and underscores (_).
    **Default Value**
    N/A
  --mask_status
    optional    string    body    **Definition**
    (Optional) Masking status.
    **Constraints**
    N/A
    **Range**
    - **MASK_EFFECTIVE**: effective.
    - **MASK_INEFFECTIVE**: ineffective.
    **Default Value**
    N/A
  --metric_name
    optional    string    body    **Definition**
    Metric name of a resource. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It allows 1 to 96 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency.
    **Default Value**
    N/A
  --namespace
    optional    string    body    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
    **Default Value**
    N/A
  --resource_id
    optional    string    body    **Definition**
    (Optional) Resource dimension value. You can specify one or more resource IDs from one dimension.
    **Constraints**
    N/A
    **Range**
    1 to 700 characters.
    **Default Value**
    N/A
  --resource_level
    optional    string    body    **Definition**
    Resource level.
    **Constraints**
    N/A
    **Range**
    - **product**: cloud product.
    - **dimension**: specific dimension.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListNotificationMasks/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListNotificationMasks/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dimensions": [
      {
        "name": "instance_id",
        "value": "4270ff17-aba3-4138-89fa-820594c39755"
      }
    ],
    "mask_id": "nm1689737291469aj38xNVLK",
    "mask_name": "mn_test",
    "mask_status": "MASK_EFFECTIVE",
    "metric_name": "cpu_util",
    "namespace": "SYS.ECS",
    "relation_ids": [
      {}
    ],
    "relation_type": "DEFAULT",
    "resource_id": "dse23xw43",
    "resource_level": "dimension"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListNotificationMasks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  notification_masks.[N].notification_mask_id
    string    **Definition**
    Masking rule ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **nm** and is followed by up to 62 characters of letters, digits, or a combination of both.
    **Default Value**
    N/A
  notification_masks.[N].mask_name
    string    **Definition**
    Masking rule name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters. It can only contain letters, digits, hyphens (-), and underscores (_).
    **Default Value**
    N/A
  notification_masks.[N].relation_type
    string    **Definition**
    Method for masking alarm notifications.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **ALARM_RULE**: by alarm rule.
    - **RESOURCE**: by resource.
    - **RESOURCE_POLICY_NOTIFICATION**: by alarm policy.
    - **RESOURCE_POLICY_ALARM**: (discarded and not recommended) by alarm policy.
    - **EVENT.SYS**: by event.
    **Default Value**
    N/A
  notification_masks.[N].relation_id
    string    **Definition**
    Association ID, which is an alarm rule ID or alarm policy ID.
    **Constraints**
    N/A
    **Range**
    It allows 1 to 64 characters and can only contain letters, digits, and hyphens (-).
    **Default Value**
    N/A
  notification_masks.[N].resource_type
    string    **Definition**
    Masked resource type.
    **Constraints**
    N/A
    **Range**
    - **ALL_INSTANCE**: all resources.
    - **MULTI_INSTANCE**: multiple instances.
    **Default Value**
    N/A
  notification_masks.[N].metric_names.[N]
    array<string>    **Definition**
    Metric name of a resource. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It allows 1 to 96 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency.
  notification_masks.[N].product_metrics.[N].dimension_name
    string    **Definition**
    Resource dimension information when the masking rule is applied by cloud product.
    **Range**
    The value contains up to 128 characters. Multiple dimensions are separated by commas (,).
  notification_masks.[N].product_metrics.[N].metric_name
    string    **Definition**
    Metric name of a resource. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It allows 1 to 96 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency.
    **Default Value**
    N/A
  notification_masks.[N].resource_level
    string    **Definition**
    Resource level.
    **Range**
    The value can be:
    - **product**: cloud product.
    - **dimension**: specific dimension.
  notification_masks.[N].product_name
    string    **Definition**
    Cloud product name specified when **Cloud product** is selected for **Resource Level**.
    **Range**
    0 to 128 characters.
  notification_masks.[N].resources.[N].namespace
    string    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
    **Default Value**
    N/A
  notification_masks.[N].resources.[N].dimension_names.[N]
    array<string>    **Definition**
    Resource dimension information. Multiple dimensions are sorted in alphabetical order and separated with commas (,).
    **Range**
    1 to 131 characters.
  notification_masks.[N].mask_status
    string    **Definition**
    Masking status.
    **Constraints**
    N/A
    **Range**
    - **UN_MASKED**: unmasked.
    - **MASK_EFFECTIVE**: effective.
    - **MASK_INEFFECTIVE**: ineffective.
    **Default Value**
    N/A
  notification_masks.[N].mask_type
    string    **Definition**
    Masking type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **START_END_TIME**: Alarms are masked by start time and end time.
    - **FOREVER_TIME**: Alarms are masked permanently.
    - **CYCLE_TIME**: Alarms are masked by period.
    **Default Value**
    N/A
  notification_masks.[N].create_time
    integer    **Definition**
    Time when the alarm masking rule was created. The value is a UNIX timestamp and the unit is millisecond.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  notification_masks.[N].update_time
    integer    **Definition**
    Time when the alarm masking was updated. The value is a UNIX timestamp and the unit is millisecond.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  notification_masks.[N].start_date
    string    **Definition**
    Masking start date.
    **Constraints**
    N/A
    **Range**
    The value contains 10 characters and is in the yyyy-MM-dd format.
    **Default Value**
    N/A
  notification_masks.[N].start_time
    string    **Definition**
    Masking start time.
    **Constraints**
    N/A
    **Range**
    The value contains eight characters in the HH:mm:ss format.
    **Default Value**
    N/A
  notification_masks.[N].end_date
    string    **Definition**
    Masking end date.
    **Constraints**
    N/A
    **Range**
    The value contains 10 characters and is in the yyyy-MM-dd format.
    **Default Value**
    N/A
  notification_masks.[N].end_time
    string    **Definition**
    Masking end time.
    **Constraints**
    N/A
    **Range**
    The value contains eight characters in the HH:mm:ss format.
    **Default Value**
    N/A
  notification_masks.[N].effective_timezone
    string    **Definition**
    Time zone, for example, **GMT-08:00**, **GMT+08:00**, or **GMT+0:00**.
    **Constraints**
    N/A
    **Range**
    1 to 16 characters
    **Default Value**
    N/A
  notification_masks.[N].policies.[N].alarm_policy_id
    string    **Definition**
    Alarm policy ID.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can contain only letters, digits, and hyphens (-).
    **Default Value**
    N/A
  notification_masks.[N].policies.[N].metric_name
    string    **Definition**
    Metric name of a resource. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It allows 1 to 96 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency.
    **Default Value**
    N/A
  notification_masks.[N].policies.[N].extra_info.origin_metric_name
    string    **Definition**
    Original metric name.
    **Range**
    [0,4,096]
  notification_masks.[N].policies.[N].extra_info.metric_prefix
    string    **Definition**
    Metric name prefix.
    **Range**
    [0,4,096]
  notification_masks.[N].policies.[N].extra_info.custom_proc_name
    string    **Definition**
    Name of a process.
    **Range**
    [0,250]
  notification_masks.[N].policies.[N].extra_info.metric_type
    string    **Definition**
    Metric type.
    **Range**
    [0,32]
  notification_masks.[N].policies.[N].period
    integer    **Definition**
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
  notification_masks.[N].policies.[N].filter
    string    **Definition**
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
  notification_masks.[N].policies.[N].comparison_operator
    string    **Definition**
    Threshold symbol.
    **Constraints**
    The threshold symbols for metric alarms are >, >=, <, <=, =, !=, cycle_decrease, cycle_increase, and cycle_wave. The threshold symbols for event alarms are >, >=, <, <=, =, and !=.
    **Range**
    The value can be **>**, **<**, **>=**, **<=**, **=**, **!=**, **cycle_decrease**, **cycle_increase**, or **cycle_wave**. **cycle_decrease** indicates the decrease relative to the last period. **cycle_increase** indicates the increase relative to the last period. **cycle_wave** indicates the increase or decrease relative to the last period.
    **Default Value**
    N/A
  notification_masks.[N].policies.[N].value
    number    **Definition**
    Alarm threshold. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    If there is only one threshold, **value** and **alarm_level** are used in pairs. If there are both **hierarchical_value** and **value**, **hierarchical_value** is used.
    **Range**
    **-1.7976931348623157e+108** to **1.7976931348623157e+108**
    **Default Value**
    N/A
  notification_masks.[N].policies.[N].hierarchical_value.critical
    number    **Definition**
    Threshold for critical alarms.
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  notification_masks.[N].policies.[N].hierarchical_value.major
    number    **Definition**
    Threshold for major alarms.
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  notification_masks.[N].policies.[N].hierarchical_value.minor
    number    **Definition**
    Threshold for minor alarms.
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  notification_masks.[N].policies.[N].hierarchical_value.info
    number    **Definition**
    Threshold for warnings.
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  notification_masks.[N].policies.[N].unit
    string    **Definition**
    Data unit.
    **Constraints**
    N/A
    **Range**
    [0,32]
    **Default Value**
    N/A
  notification_masks.[N].policies.[N].count
    integer    **Definition**
    Number of times that the alarm triggering conditions are met.
    **Constraints**
    N/A
    **Range**
    For event alarms, the value ranges from **1** to **180**. For metric and website alarms, the value can be **1**, **2**, **3**, **4**, **5**, **10**, **15**, **30**, **60**, **90**, **120**, or **180**.
    **Default Value**
    N/A
  notification_masks.[N].policies.[N].type
    string    **Definition**
    Alarm policy type. This parameter has been deprecated.
    **Range**
    N/A
  notification_masks.[N].policies.[N].suppress_duration
    integer    **Definition**
    Alarm suppression duration, in seconds. This parameter corresponds to the last field in the alarm policy when you create an alarm rule. This field is used to mitigate frequent alarm occurrences.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **0**: A metric alarm is generated only once. An event alarm is not suppressed in the immediate triggering scenario, and is generated only once in the accumulated triggering scenario.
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
  notification_masks.[N].policies.[N].alarm_level
    integer    **Definition**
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
  notification_masks.[N].policies.[N].namespace
    string    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
    **Default Value**
    N/A
  notification_masks.[N].policies.[N].dimension_name
    string    **Definition**
    Resource dimension information when the masking rule is applied by cloud product. Use commas (,) to separate multiple dimensions.
    **Range**
    0 to 128 characters.
  notification_masks.[N].policies.[N].selected_unit
    string    **Definition**
    The unit you selected, which is used for subsequent metric data display and calculation. A maximum of 64 characters are allowed.
    **Constraints**
    N/A
    **Range**
    0 to 64 characters
    **Default Value**
    N/A
  count
    integer    **Definition**
    Total number of alarm notification masking rules.
    **Range**
    [0,99999]
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 100,
  "notification_masks": [
    "string"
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
