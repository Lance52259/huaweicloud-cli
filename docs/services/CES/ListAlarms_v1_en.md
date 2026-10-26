# ListAlarms

This API is used to query alarm rules. You can specify the paging parameters to limit the number of query results displayed on a page. You can also set the sorting order of query results. When you use this API to query alarm rules for multiple resources and policies, it returns only one alarm policy. In this case, use [Querying Alarm Rules (Recommended)](ListAlarmRules.xml) and the console functions together.

- Service: CES (CES)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/alarms`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID. To query all enterprise projects, set this parameter to **all_granted_eps**.
    To query a specific enterprise project, set this parameter to the ID of that enterprise project. For details, see [[Obtaining a Project ID](https://support.huaweicloud.com/en-us/api-ces/ces_03_0057.html)](tag:hc)[[Obtaining a Project ID](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0057.html)](tag:hk)[[Obtaining a Project ID](https://support.huaweicloud.com/eu/api-ces/ces_03_0057.html)](tag:hws_eu)[[Obtaining a Project ID](ces_03_0057.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value contains 36 characters. It can only contain lowercase letters, digits, hyphens (-), and underscores (_). The value can also be **0** (the default enterprise project) or **all_granted_eps** (all enterprise projects).
    **Default Value**
    all_granted_eps
  --limit
    optional    integer    query    **Definition**
    Number of records that can be returned.
    **Constraints**
    N/A
    **Range**
    (0,100]
    **Default Value**
    **100**
  --order
    optional    string    query    **Definition**
    Result sorting method, which is sorted by creation time.
    **Constraints**
    N/A
    **Range**
    Enumeration values:
    - **asc**: ascending order.
    - **desc**: descending order.
    **Default Value**
    desc
  --start
    optional    string    query    **Definition**
    Pagination start value. The value is **alarm_id**.
    **Constraints**
    N/A
    **Range**
    The value starts with **al** and is followed by 22 characters of letters, digits, or a combination of both. The value can contain a total of 24 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListAlarms/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListAlarms/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "order": "value",
    "start": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListAlarms/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metric_alarms.[N].alarm_name
    string    **Definition**
    Alarm name.
    **Range**
    The value allows 1 to 128 characters and can only contain digits, letters, underscores (_), and hyphens (-).
  metric_alarms.[N].alarm_description
    string    **Definition**
    Alarm description.
    **Range**
    [0,256]
  metric_alarms.[N].relation_id
    string    **Definition**
    Alarm rule ID or resource group ID.
    **Range**
    N/A
  metric_alarms.[N].metric.namespace
    string    **Definition**
    Metric namespace. For example, the ECS namespace is **SYS.ECS**, and the DDS namespace is **SYS.DDS**. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us.api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value is in the service.item format and allows 3 to 32 characters. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_).
  metric_alarms.[N].metric.dimensions.[N].name
    string    **Definition**
    Monitoring dimension name. For example, the dimension of an ECS is **instance_id**. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). 1 to 32 characters.
  metric_alarms.[N].metric.dimensions.[N].value
    string    **Definition**
    Monitoring dimension value, for example, the ECS ID.
    **Range**
    [0,256]
  metric_alarms.[N].metric.metric_name
    string    **Definition**
    Metric name of the resource. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency. For details about the metric names of each service, see their documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value must start with a letter and allow 1 to 96 characters. It can only contain letters, digits, and underscores (_).
  metric_alarms.[N].metric.resource_group_id
    string    **Definition**
    ID of the resource group selected during the alarm rule creation, for example, **rg1603786526428bWbVmk4rP**.
    **Range**
    The value can contain 1 to 64 characters and can only contain letters, digits, hyphens (-), and underscores (_).
  metric_alarms.[N].metric.resource_group_name
    string    **Definition**
    Name of the resource group selected during the alarm rule creation, for example, **Resource-Group-ECS-01**.
    **Range**
    0 to 128 characters
  metric_alarms.[N].condition.comparison_operator
    string    **Definition**
    Threshold symbol.
    **Range**
    The value can be **>**, **<**, **>=**, **<=**, **=**, **!=**, **cycle_decrease**, **cycle_increase**, or **cycle_wave**. **cycle_decrease** indicates the decrease relative to the last period. **cycle_increase** indicates the increase relative to the last period. **cycle_wave** indicates the increase or decrease relative to the last period.
  metric_alarms.[N].condition.count
    integer    **Definition**
    Number of consecutive times that an alarm is triggered.
    **Range**
    An integer ranging from 1 to 5.
  metric_alarms.[N].condition.filter
    string    **Definition**
    Data aggregation method.
    **Range**
    The value can be:
    - **average**: average value
    - **variance**
    - **min**: minimum value
    - **max**: maximum value
    - **sum**
  metric_alarms.[N].condition.period
    integer    **Definition**
    Metric period, in seconds. For details about the original metric period for each cloud service, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value can be:
    - **0**: The alarm is triggered immediately. This value applies only to event scenarios.
    - **1**: original metric period. For example, if the original period of an RDS metric is 60s, the metric data is collected and calculated every 60s.
    - **300**: The metric data is collected and calculated every 5 minutes.
    - **1200**: The metric data is collected and calculated every 20 minutes.
    - **3600**: The metric data is collected and calculated every hour.
    - **14400**: The metric data is collected and calculated every 4 hours.
    - **86400**: The metric data is collected and calculated every day.
  metric_alarms.[N].condition.unit
    string    **Definition**
    Original data unit.
    **Range**
    0 to 32 characters.
  metric_alarms.[N].condition.selected_unit
    string    **Definition**
    Data unit.
    **Range**
    0 to 32 characters.
  metric_alarms.[N].condition.value
    number    **Definition**
    Alarm threshold. For detailed thresholds, see the value range of each metric in the appendix. For example, you can set ECS **cpu_util** in [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg) to **80**.
    **Range**
    **-1.7976931348623157e+108** to **1.7976931348623157e+108**
  metric_alarms.[N].condition.suppress_duration
    integer    **Definition**
    Alarm suppression duration, in seconds. This parameter corresponds to the last field in the alarm policy when you create an alarm rule. This field is used to mitigate frequent alarm occurrences.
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
  metric_alarms.[N].alarm_enabled
    boolean    **Definition**
    Whether to enable the alarm rule.
    **Range**
    A boolean value.
    - **true**: enabled.
    - **false**: disabled.
  metric_alarms.[N].alarm_level
    integer    **Definition**
    Alarm severity.
    **Range**
    The value can be:
    - **1**: critical.
    - **2**: major.
    - **3**: minor.
    - **4**: warning.
  metric_alarms.[N].alarm_type
    string    **Definition**
    Alarm type.
    **Range**
    For event alarms, the alarm type is **EVENT.SYS** (system events) or **EVENT.CUSTOM** (custom events).
    For alarms generated for resource groups, the alarm type is **RESOURCE_GROUP**.
    For alarms generated for specific resources, the alarm type is **MULTI_INSTANCE**.
    - **EVENT.SYS**: The alarm rule is created for system events.
    - **EVENT.CUSTOM**: The alarm rule is created for custom events.
    - **RESOURCE_GROUP**: The alarm rule is created for resource groups.
    - **MULTI_INSTANCE**: The alarm rule is created for specific resources.
  metric_alarms.[N].alarm_action_enabled
    boolean    **Definition**
    Whether to enable alarm notifications when the alarm is triggered.
    **Range**
    A boolean value.
    - **true**: enabled.
    - **false**: disabled.
  metric_alarms.[N].ignore_insufficient_data
    boolean    **Definition**
    Whether to generate an alarm record due to insufficient data (no notification is sent).
    **Range**
    The value can be:
    - **true**: An alarm record is generated due to insufficient data.
    - **false**: No alarm record is generated due to insufficient data.
  metric_alarms.[N].alarm_actions.[N].type
    string    **Definition**
    Alarm notification type.
    **Range**
    - **notification**: notification groups or topic subscriptions.
    - **autoscaling**: AS notifications. This value is used only for AS.
  metric_alarms.[N].alarm_actions.[N].notificationList.[N]
    array<string>    **Definition**
    Recipient ID.
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
  metric_alarms.[N].ok_actions.[N].type
    string    **Definition**
    Alarm notification type.
    **Range**
    - **notification**: notification groups or topic subscriptions.
    - **autoscaling**: AS notifications. This value is used only for AS.
  metric_alarms.[N].ok_actions.[N].notificationList.[N]
    array<string>    **Definition**
    Recipient ID.
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
  metric_alarms.[N].insufficientdata_actions.[N].type
    string    **Definition**
    Alarm notification type.
    **Range**
    - **notification**: notification groups or topic subscriptions.
    - **autoscaling**: AS notifications. This value is used only for AS.
  metric_alarms.[N].insufficientdata_actions.[N].notificationList.[N]
    array<string>    **Definition**
    Recipient ID.
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
  metric_alarms.[N].alarm_action_begin_time
    string    **Definition**
    Time when an alarm rule is applied. Notifications are sent only within the validity period of the alarm rule. For example, if **alarm_action_begin_time** is set to **08:00** and **alarm_action_end_time** is set to **20:00**, notifications are sent only from 08:00 to 20:00.
    **Range**
    The value allows 1 to 64 characters and can only contain digits and colons (:).
  metric_alarms.[N].alarm_action_end_time
    string    **Definition**
    Time when an alarm rule becomes invalid. For example, if **alarm_action_begin_time** is set to **08:00** and **alarm_action_end_time** is set to **20:00**, notifications are sent only from 08:00 to 20:00.
    **Range**
    The value allows 1 to 64 characters and can only contain digits and colons (:).
  metric_alarms.[N].effective_timezone
    string    **Definition**
    Time zone, for example, **GMT-08:00**, **GMT+08:00**, or **GMT+0:00**.
    **Range**
    1 to 16 characters
  metric_alarms.[N].alarm_id
    string    **Definition**
    Alarm rule ID.
    **Range**
    The value starts with **al** and is followed by 22 characters that may include letters, digits, or a combination of both. The value can contain a total of 24 characters.
  metric_alarms.[N].update_time
    integer    **Definition**
    Time when the alarm status changed. The value is a UNIX timestamp in milliseconds.
    **Range**
    0 - 9999999999999
  metric_alarms.[N].alarm_state
    string    **Definition**
    Alarm status.
    **Range**
    The value can only be **ok**, **alarm**, or **insufficient_data**.
    - **ok**: normal.
    - **alarm**: active.
    - **insufficient_data**: insufficient data.
  metric_alarms.[N].enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    **Range**
    The value allows 36 characters and can only contain lowercase letters, digits, hyphens (-), and underscores (_). The value can also be **0** (default enterprise project ID) or **all_granted_eps** (all enterprise project IDs).
  meta_data.count
    integer    **Definition**
    Number of records that can be returned.
    **Range**
    0 - 2147483647
  meta_data.total
    integer    **Definition**
    Total number of query results.
    **Range**
    0 - 2147483647
  meta_data.marker
    string    **Definition**
    Start of the next page, which is used for pagination. For example, you have queried 10 records this time and **alarm_id** of the tenth record is **al1441967036681YkazZ0deN**. In your next query, you can set **start** to **al1441967036681YkazZ0deN** to begin from the subsequent alarm rule ID.
    **Range**
    1–9999
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "meta_data": {
    "count": 1,
    "marker": "",
    "total": 1
  },
  "metric_alarms": [
    {
      "alarm_action_enabled": true,
      "alarm_actions": [
        {
          "notificationList": [
            "urn:smn:southchina:68438a86d98e427e907e0097b7e35d48:sd"
          ],
          "type": "notification"
        }
      ],
      "alarm_description": "",
      "alarm_enabled": true,
      "alarm_id": "al1604473956229Ym1m1Wx6e",
      "alarm_level": 2,
      "alarm_name": "alarm-rp0E",
      "alarm_state": "insufficient_data",
      "alarm_type": "MULTI_INSTANCE",
      "condition": {
        "comparison_operator": "\u003e=",
        "count": 1,
        "filter": "average",
        "period": 300,
        "selected_unit": "",
        "unit": "B/s",
        "value": 6
      },
      "enterprise_project_id": "0",
      "ignore_insufficient_data": false,
      "insufficientdata_actions": [],
      "metric": {
        "dimensions": [
          {
            "name": "instance_id",
            "value": "33328f02-3814-422e-b688-bfdba93d4051"
          }
        ],
        "metric_name": "network_outgoing_bytes_rate_inband",
        "namespace": "SYS.ECS"
      },
      "ok_actions": [
        {
          "notificationList": [
            "urn:smn:southchina:68438a86d98e427e907e0097b7e35d48:sd"
          ],
          "type": "notification"
        }
      ],
      "relation_id": "",
      "update_time": 1604473956000
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
