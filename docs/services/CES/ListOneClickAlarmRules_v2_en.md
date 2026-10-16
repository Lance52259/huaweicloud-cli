# ListOneClickAlarmRules

This API is used to query alarm rules of a service in one-click monitoring.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/one-click-alarms/{{one_click_alarm_id}}/alarms`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --one_click_alarm_id
    required    string    path    **Definition**
    One-click monitoring ID for a service.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can contain only letters and digits.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CES ListOneClickAlarmRules/v2 --cli-profile=profileName --project_id=value --one_click_alarm_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  alarms.[N].alarm_id
    string    **Definition**
    Alarm rule ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **al** and is followed by 22 characters that may include letters, digits, or a combination of both.
    **Default Value**
    N/A
  alarms.[N].name
    string    **Definition**
    Alarm name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters and can only contain digits, letters, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  alarms.[N].description
    string    **Definition**
    Alarm description.
    **Constraints**
    N/A
    **Range**
    [0,256]
    **Default Value**
    N/A
  alarms.[N].namespace
    string    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
    **Default Value**
    N/A
  alarms.[N].policies.[N].alarm_policy_id
    string    **Definition**
    Alarm policy ID.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can contain only letters, digits, and hyphens (-).
    **Default Value**
    N/A
  alarms.[N].policies.[N].metric_name
    string    **Definition**
    Metric name of a resource. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It allows 1 to 96 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency.
    **Default Value**
    N/A
  alarms.[N].policies.[N].period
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
  alarms.[N].policies.[N].filter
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
  alarms.[N].policies.[N].comparison_operator
    string    **Definition**
    Threshold symbol.
    **Constraints**
    The threshold symbols for metric alarms are >, >=, <, <=, =, !=, cycle_decrease, cycle_increase, and cycle_wave. The threshold symbols for event alarms are >, >=, <, <=, =, and !=.
    **Range**
    The value can be **>**, **<**, **>=**, **<=**, **=**, **!=**, **cycle_decrease**, **cycle_increase**, or **cycle_wave**. **cycle_decrease** indicates the decrease relative to the last period. **cycle_increase** indicates the increase relative to the last period. **cycle_wave** indicates the increase or decrease relative to the last period.
    **Default Value**
    N/A
  alarms.[N].policies.[N].value
    number    **Definition**
    Alarm threshold. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    If there is only one threshold, **value** and **alarm_level** are used in pairs. If there are both **hierarchical_value** and **value**, **hierarchical_value** is used.
    **Range**
    **-1.7976931348623157e+108** to **1.7976931348623157e+108**
    **Default Value**
    N/A
  alarms.[N].policies.[N].hierarchical_value.critical
    number    **Definition**
    Threshold for critical alarms.
    **Constraints**
    N/A
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **Default Value**
    N/A
  alarms.[N].policies.[N].hierarchical_value.major
    number    **Definition**
    Threshold for major alarms.
    **Constraints**
    N/A
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **Default Value**
    N/A
  alarms.[N].policies.[N].hierarchical_value.minor
    number    **Definition**
    Threshold for minor alarms.
    **Constraints**
    N/A
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **Default Value**
    N/A
  alarms.[N].policies.[N].hierarchical_value.info
    number    **Definition**
    Threshold for warnings.
    **Constraints**
    N/A
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **Default Value**
    N/A
  alarms.[N].policies.[N].unit
    string    **Definition**
    Data unit.
    **Constraints**
    N/A
    **Range**
    [0,32]
    **Default Value**
    N/A
  alarms.[N].policies.[N].count
    integer    **Definition**
    Number of times that the alarm triggering conditions are met.
    **Constraints**
    N/A
    **Range**
    For event alarms, the value ranges from **1** to **180**. For metric and website alarms, the value can be **1**, **2**, **3**, **4**, **5**, **10**, **15**, **30**, **60**, **90**, **120**, or **180**.
    **Default Value**
    N/A
  alarms.[N].policies.[N].suppress_duration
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
  alarms.[N].policies.[N].level
    integer    **Definition**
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
  alarms.[N].policies.[N].enabled
    boolean    **Definition**
    Whether to enable one-click monitoring.
    **Constraints**
    N/A
    **Range**
    - **true**: enabled.
    - **false**: disabled.
    **Default Value**
    true
  alarms.[N].policies.[N].selected_unit
    string    **Definition**
    The unit you selected, which is used for subsequent metric data display and calculation. A maximum of 64 characters are allowed.
    **Constraints**
    N/A
    **Range**
    0 to 64 characters
    **Default Value**
    N/A
  alarms.[N].resources.[N].resource_group_id
    string    **Definition**
    Resource group ID. This parameter is available when the monitoring scope is **Resource groups**.
    **Range**
    The value starts with **rg** and is followed by 22 characters of letters, digits, or a combination of both.
  alarms.[N].resources.[N].resource_group_name
    string    **Definition**
    Resource group name. This parameter is available when the monitoring scope is **Resource groups**.
    **Range**
    1 to 128 characters.
  alarms.[N].resources.[N].dimensions.[N].name
    string    **Definition**
    Resource dimension name.
    **Range**
    The value must start with a letter and can contain 1 to 32 characters.
  alarms.[N].resources.[N].dimensions.[N].value
    string    **Definition**
    Resource dimension value.
    **Range**
    0 to 256 characters.
  alarms.[N].type
    string    **Definition**
    Alarm rule type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **ALL_INSTANCE**: The alarm rule is created for all resources.
    - **RESOURCE_GROUP**: The alarm rule is created for resource groups.
    - **MULTI_INSTANCE**: The alarm rule is created for specific resources.
    - **EVENT.SYS**: The alarm rule is created for system events.
    - - **EVENT.CUSTOM**: The alarm rule is created for custom events.
    - **DNSHealthCheck**: The alarm rule is created for health check.
    **Default Value**
    N/A
  alarms.[N].enabled
    boolean    **Definition**
    Whether to enable the alarm rule.
    **Constraints**
    N/A
    **Range**
    A boolean value.
    - **true**: enabled
    - **false**: disabled
    **Default Value**
    **true**
  alarms.[N].notification_enabled
    boolean    **Definition**
    Whether to enable alarm notifications. If **notification_enabled** is set to **true**, you must specify either **alarm_notifications** or **ok_notifications**.
    **Constraints**
    N/A
    **Range**
    A boolean value, which can be:
    - **true**: enabled.
    - **false**: disabled.
    **Default Value**
    true
  alarms.[N].alarm_notifications.[N].type
    string    **Definition**
    Notification type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **notification**: notification groups or topic subscriptions
    - **contact**: cloud account contacts
    - **contactGroup**: notification groups (deprecated)
    - **autoscaling**: AS notifications. This value is used only for AS.
    - **groupwatch**: deprecated
    - **ecsRecovery**: deprecated
    - **iecAction**: deprecated
    **Default Value**
    N/A
  alarms.[N].alarm_notifications.[N].notification_list.[N]
    array<string>    **Definition**
    URN of the SMN topic linked to a notification group or recipient.
    **Constraints**
    N/A
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
    **Default Value**
    N/A
  alarms.[N].ok_notifications.[N].type
    string    **Definition**
    Notification type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **notification**: notification groups or topic subscriptions
    - **contact**: cloud account contacts
    - **contactGroup**: notification groups (deprecated)
    - **autoscaling**: AS notifications. This value is used only for AS.
    - **groupwatch**: deprecated
    - **ecsRecovery**: deprecated
    - **iecAction**: deprecated
    **Default Value**
    N/A
  alarms.[N].ok_notifications.[N].notification_list.[N]
    array<string>    **Definition**
    URN of the SMN topic linked to a notification group or recipient.
    **Constraints**
    N/A
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
    **Default Value**
    N/A
  alarms.[N].notification_begin_time
    string    **Definition**
    Time when alarm notifications were enabled. Example: **00:00**
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can only contain digits and colons (:).
    **Default Value**
    N/A
  alarms.[N].notification_end_time
    string    **Definition**
    Time when alarm notifications were disabled. Example: **08:00**
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can only contain digits and colons (:).
    **Default Value**
    N/A
  alarms.[N].effective_timezone
    string    **Definition**
    Time zone, for example, **GMT-08:00**, **GMT+08:00**, or **GMT+0:00**.
    **Constraints**
    N/A
    **Range**
    1 to 16 characters
    **Default Value**
    N/A
  alarms.[N].notification_manner
    string    Notification mode, which can be **NOTIFICATION_GROUP** (notification groups), **TOPIC_SUBSCRIPTION** (topic subscriptions), or **NOTIFICATION_POLICY** (notification policies).
  alarms.[N].notification_policy_ids.[N]
    array<string>    Notification policy ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarms": [
    {
      "alarm_id": "al123232232341232132",
      "alarm_notifications": [
        {
          "notification_list": [
            "urn:smn:123"
          ],
          "type": "notification"
        }
      ],
      "description": "hello world",
      "enabled": true,
      "name": "alarm1",
      "namespace": "SYS.ECS",
      "notification_begin_time": "00:00",
      "notification_enabled": true,
      "notification_end_time": "23:59",
      "notification_manner": "NOTIFICATION_POLICY",
      "notification_policy_ids": [
        "np15563156337845e8A2Wv63"
      ],
      "ok_notifications": [
        {
          "notification_list": [
            "urn:smn:123"
          ],
          "type": "notification"
        }
      ],
      "policies": [
        {
          "alarm_policy_id": "alxdxxxdsw12321321",
          "comparison_operator": "",
          "count": 100,
          "enabled": true,
          "filter": "max",
          "level": 2,
          "metric_name": "cpu_util",
          "period": 0,
          "suppress_duration": 0,
          "unit": "%",
          "value": 1.7976931348623156e+108
        }
      ],
      "resources": [
        {
          "dimensions": [
            {
              "name": "string",
              "value": "string"
            }
          ]
        }
      ],
      "type": "EVENT.SYS"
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
