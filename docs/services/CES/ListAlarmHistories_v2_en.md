# ListAlarmHistories

This API is used to query alarm records.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/alarm-histories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_id
    optional    array<string>    query    **Definition**:
    List of alarm IDs. Alarm ID. It starts with **al** and is followed by 22 characters, including letters or digits.
    **Constraints**:
    The list can contain a maximum of 50 alarm IDs.
  --alarm_type
    optional    string    query    **Definition**
    Alarm type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **event**: event alarms.
    - **metric**: metric alarms.
    **Default Value**
    N/A
  --create_time_from
    optional    string    query    **Definition**
    Start time of the period during which alarm records are generated, for example, **2022-02-10T10:05:46+08:00**.
    **Constraints**
    N/A
    **Range**
    0 to 64 characters.
    **Default Value**
    N/A
  --create_time_to
    optional    string    query    **Definition**
    End time of the period during which alarm records are created, for example, **2022-02-10T10:05:47+08:00**.
    **Constraints**
    N/A
    **Range**
    0 to 64 characters.
    **Default Value**
    N/A
  --from
    optional    string    query    **Definition**
    Start time of the period during which alarm records are updated, for example, **2022-02-10T10:05:46+08:00**.
    **Constraints**
    N/A
    **Range**
    0 to 64 characters.
    **Default Value**
    N/A
  --level
    optional    integer    query    **Definition**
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
    N/A
  --limit
    optional    integer    query    **Definition**
    Pagination offset.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 1 to 100.
    **Default Value**
    100
  --mask_status
    optional    string    query    **Definition**
    Alarm rule masking status.
    **Constraints**
    N/A
    **Range**
    - **UN_MASKED**: not masked.
    - **MASKED**: masked.
    **Default Value**
    N/A
  --name
    optional    string    query    **Definition**:
    Alarm rule name.
    **Constraints**:
    None
    **Value range**:
    The value can contain a maximum of 128 characters.
    **Default value**:
    None
  --namespace
    optional    string    query    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Pagination offset.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 0 to 1,000,000,000.
    **Default Value**
    0
  --order_by
    optional    string    query    **Definition**
    Keyword for sorting alarms.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **first_alarm_time**: time when an alarm is generated.
    - **update_time**: time when an alarm is updated.
    - **alarm_level**: alarm severity.
    - **record_id**: primary key of the table record.
    **Default Value**
    update_time
  --record_id
    optional    string    query    **Definition**
    Alarm SN. The rule for generating alarm SNs is optimized from **ah1655717086704DEnBrJ999** to **ah251222T092004SAD2yARym**.
    **Constraints**
    N/A
    **Range**
    The value can contain 24 characters. It starts with **ah** and is followed by 22 characters, including letters or digits.
    **Default Value**
    N/A
  --resource_id
    optional    string    query    **Definition**
    ID of a resource in an alarm rule.
    **Constraints**
    N/A
    **Range**
    If the resource has multiple dimensions, the resource IDs are sorted in ascending alphabetical order and separated by commas (,). 0 to 2,048 characters.
    **Default Value**
    N/A
  --status
    optional    array<string>    query    **Definition**
    Alarm rule statuses.
    **Range**
    The value can be:
    - **ok**: resolved.
    - **alarm**: in alarm.
    - **invalid**: invalid.
    - **insufficient_data**: insufficient data.
    - **ok_manual**: resolved (manually).
    **Constraints**
    You can specify up to three statuses.
  --to
    optional    string    query    **Definition**
    End time of the period during which alarm records are updated, for example, **2022-02-10T10:05:47+08:00**.
    **Constraints**
    N/A
    **Range**
    0 to 64 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListAlarmHistories/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListAlarmHistories/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alarm_id": [
      "value1"
    ],
    "alarm_type": "value",
    "create_time_from": "value",
    "create_time_to": "value",
    "from": "value",
    "level": 1,
    "limit": 1,
    "mask_status": "value",
    "name": "value",
    "namespace": "value",
    "offset": 1,
    "order_by": "value",
    "record_id": "value",
    "resource_id": "value",
    "status": [
      "value1"
    ],
    "to": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListAlarmHistories/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  alarm_histories.[N].record_id
    string    **Definition**
    Alarm SN. The rule for generating alarm SNs is optimized from **ah1655717086704DEnBrJ999** to **ah251222T092004SAD2yARym**.
    **Range**
    The value can contain 24 characters. It starts with **ah** and is followed by 22 characters, including letters or digits.
  alarm_histories.[N].alarm_id
    string    **Definition**
    Alarm rule ID.
    **Range**
    The value starts with **al** and is followed by 22 characters of letters, digits, or a combination of both.
  alarm_histories.[N].name
    string    **Definition**
    Alarm name.
    **Range**
    The value allows 1 to 128 characters and can only contain letters, digits, underscores (_), and hyphens (-).
  alarm_histories.[N].status
    string    **Definition**
    Alarm rule status.
    **Range**
    The value can be:
    - **ok**: normal.
    - **alarm**: active.
    - **invalid**: invalid.
    - **insufficient_data**: insufficient data.
    - **ok_manual**: manually cleared.
  alarm_histories.[N].level
    integer    **Definition**
    Alarm severity.
    **Range**
    The value can be:
    - **1**: critical.
    - **2**: major.
    - **3**: minor.
    - **4**: warning.
  alarm_histories.[N].type
    string    **Definition**
    Alarm rule type.
    **Range**
    The value can be:
    - **ALL_INSTANCE**: alarms for metrics of all resources.
    - **RESOURCE_GROUP**: alarms for metrics of resources in a resource group.
    - **MULTI_INSTANCE**: alarm for metrics of specified resources.
    - **EVENT.SYS**: system event alarms.
    - **EVENT.CUSTOM**: custom event alarms.
    - **DNSHealthCheck**: health check alarms.
  alarm_histories.[N].action_enabled
    boolean    **Definition**
    Whether to send notifications.
    **Range**
    - **true**: Notifications will be sent.
    - **false**: Notifications will not be sent.
  alarm_histories.[N].begin_time
    string    **Definition**:
    UTC time when the alarm was generated.
    **Value range**:
    None
  alarm_histories.[N].end_time
    string    **Definition**:
    Alarm end time (UTC time).
    **Value range**:
    None
  alarm_histories.[N].first_alarm_time
    string    **Definition**:
    UTC time when the alarm was generated for the first time.
    **Value range**:
    None
  alarm_histories.[N].last_alarm_time
    string    **Definition**:
    UTC time when the alarm was generated for the last time.
    **Value range**:
    None
  alarm_histories.[N].alarm_recovery_time
    string    **Definition**:
    UTC time when the alarm was cleared.
    **Value range**:
    None
  alarm_histories.[N].metric.namespace
    string    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain up to 32 characters.
  alarm_histories.[N].metric.metric_name
    string    **Definition**
    Metric name of a resource. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It allows 1 to 96 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency.
  alarm_histories.[N].metric.dimensions.[N].name
    string    **Definition**
    Dimension name of a resource. For example, the dimension of an ECS is **instance_id**. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It can contain 1 to 32 characters.
  alarm_histories.[N].metric.dimensions.[N].value
    string    **Definition**:
    Resource dimension value, which is an instance ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
    **Value range**:
    The value can contain 1 to 256 characters.
  alarm_histories.[N].condition.period
    integer    **Definition**
    Metric period, in seconds. For details about the original metric period for each cloud service, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    **0**: default value. For example, this value can be used for event alarms.
    **1**: original metric period. For example, if the original period of an RDS metric is 60s, the metric data is collected and calculated every 60s.
    **300**: The metric data is collected and calculated every 5 minutes.
    **1200**: The metric data is collected and calculated every 20 minutes.
    **3600**: The metric data is collected and calculated every 60 minutes.
    **14400**: The metric data is collected and calculated every 4 hours.
    **86400**: The metric data is collected and calculated every day.
  alarm_histories.[N].condition.filter
    string    **Definition**
    Aggregation method.
    **Range**
    - **average**
    - **variance**
    - **min**: minimum value.
    - **max**: maximum value.
    - **sum**
  alarm_histories.[N].condition.comparison_operator
    string    **Definition**
    Threshold symbol.
    **Range**
    The value can be: The value can be **>**, **<**, **>=**, **<=**, **=**, **!=**, **cycle_decrease**, **cycle_increase**, or **cycle_wave**. **cycle_decrease** indicates the decrease relative to the last period. **cycle_increase** indicates the increase relative to the last period. **cycle_wave** indicates the increase or decrease relative to the last period.
  alarm_histories.[N].condition.value
    number    **Definition**
    Alarm threshold.
    **Range**
    For detailed thresholds, see the value range of each metric in the appendix. For example, you can set ECS **cpu_util** in [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg) to **80**. **-1.7976931348623157e+108** to **1.7976931348623157e+108**
  alarm_histories.[N].condition.unit
    string    **Definition**:
    Data unit.
    **Value range**:
    The value can contain a maximum of 32 characters.
  alarm_histories.[N].condition.count
    integer    **Definition**
    Number of consecutive alarm triggers.
    **Range**
    [1,180]
  alarm_histories.[N].condition.suppress_duration
    integer    **Definition**
    Alarm suppression duration (alarm interval), in seconds. This parameter corresponds to the last field in the alarm policy when you create an alarm rule. This field is used to mitigate frequent alarm occurrences.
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
  alarm_histories.[N].additional_info.resource_id
    string    **Definition**
    Resource ID corresponding to the alarm record, for example, **22d98f6c-16d2-4c2d-b424-50e79d82838f**.
    **Range**
    0 to 128 characters.
  alarm_histories.[N].additional_info.resource_name
    string    **Definition**
    Resource name corresponding to the alarm record, for example, **ECS-Test01**.
    **Range**
    0 to 128 characters.
  alarm_histories.[N].additional_info.event_id
    string    **Definition**:
    ID of the event in the alarm record, for example, **ev16031292300990kKN8p17J**.
    **Value range**:
    The value can contain a maximum of 24 characters.
  alarm_histories.[N].alarm_actions.[N].type
    string    **Definition**
    Notification type.
    **Range**
    The value can be:
    - **notification**: notification groups or topic subscriptions.
    - **contact**: cloud account contacts.
    - **contactGroup**: notification groups (deprecated).
    - **autoscaling**: AS notifications. This value is used only for AS.
    - **groupwatch**: deprecated.
    - **ecsRecovery**: deprecated.
    - **iecAction**: deprecated.
  alarm_histories.[N].alarm_actions.[N].notification_list.[N]
    array<string>    **Definition**:
    Unique resource identifier of the topic.
    **Value range**:
    None
  alarm_histories.[N].ok_actions.[N].type
    string    **Definition**
    Notification type.
    **Range**
    The value can be:
    - **notification**: notification groups or topic subscriptions.
    - **contact**: cloud account contacts.
    - **contactGroup**: notification groups (deprecated).
    - **autoscaling**: AS notifications. This value is used only for AS.
    - **groupwatch**: deprecated.
    - **ecsRecovery**: deprecated.
    - **iecAction**: deprecated.
  alarm_histories.[N].ok_actions.[N].notification_list.[N]
    array<string>    **Definition**:
    Unique resource identifier of the topic.
    **Value range**:
    None
  alarm_histories.[N].data_points.[N].time
    string    **Definition**:
    UTC time when the resource monitoring data of the alarm record is reported.
    **Value range**:
    The value can contain 1 to 64 characters.
  alarm_histories.[N].data_points.[N].value
    number    **Definition**
    Resource monitoring data of the alarm record at the time point, for example, **7.019**.
    **Range**
    An integer ranging from **-1.7976931348623157e+108** to **1.7976931348623157e+108**.
  alarm_histories.[N].mask_status
    string    **Definition**
    Alarm masking status.
    **Range**
    - **MASKED**: masked.
    - **UN_MASKED**: unmasked.
  count
    integer    **Definition**
    Total number of alarm records.
    **Range**
    [0,2147483647]
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_histories": [
    {
      "action_enabled": false,
      "additional_info": {
        "event_id": "",
        "resource_id": "",
        "resource_name": ""
      },
      "alarm_actions": [],
      "alarm_id": "al1604473987569z6n6nkpm1",
      "alarm_recovery_time": "2024-02-11T08:48:08+08:00",
      "begin_time": "2024-02-11T05:48:08+08:00",
      "condition": {
        "comparison_operator": "\u003e=",
        "count": 3,
        "filter": "average",
        "period": 1,
        "suppress_duration": 3600,
        "unit": "",
        "value": 0
      },
      "data_points": [
        {
          "time": "2022-06-22T16:38:02+08:00",
          "value": 873.1507798960139
        },
        {
          "time": "2022-06-22T16:28:02+08:00",
          "value": 883.1507798960139
        },
        {
          "time": "2022-06-22T16:18:02+08:00",
          "value": 873.4
        }
      ],
      "end_time": "2024-02-11T08:48:08+08:00",
      "first_alarm_time": "2024-02-11T06:48:08+08:00",
      "last_alarm_time": "2024-02-11T08:48:08+08:00",
      "level": 2,
      "mask_status": "UN_MASKED",
      "metric": {
        "dimensions": [
          {
            "name": "bandwidth_id",
            "value": "79a9cc0c-f626-4f15-bf99-a1f184107f88"
          }
        ],
        "metric_name": "downstream_bandwidth",
        "namespace": "SYS.VPC"
      },
      "name": "TC_CES_FunctionBaseline_Alarm_008",
      "ok_actions": [],
      "record_id": "ah251222T092004SAD2yARym",
      "status": "alarm",
      "type": "ALL_INSTANCE"
    }
  ],
  "count": 103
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
