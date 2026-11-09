# CreateOneClickAlarm

This API is used to enable one-click monitoring.

- Service: CES (CES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/one-click-alarms`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dimension_names.event.[N]
    required    array<string>    body    **Definition**
    Event dimension name. Multiple dimensions are separated with commas (,) in alphabetical order.
    **Constraints**
    N/A
    **Range**
    0 to 131 characters.
    **Default Value**
    N/A
  --dimension_names.metric.[N]
    required    array<string>    body    **Definition**
    Dimension name. Multiple dimensions are separated with commas (,) in alphabetical order.
    **Constraints**
    N/A
    **Range**
    1 to 131 characters.
    **Default Value**
    N/A
  --notification_enabled
    required    boolean    body    **Definition**
    Whether to enable alarm notifications. If **notification_enabled** is set to **true**, you must specify either **alarm_notifications** or **ok_notifications**.
    **Constraints**
    N/A
    **Range**
    A boolean value, which can be:
    - **true**: enabled.
    - **false**: disabled.
    **Default Value**
    true
  --one_click_alarm_id
    required    string    body    **Definition**
    One-click monitoring rule ID.
    **Constraints**
    N/A
    **Range**
    The value allows only letters and digits and can contain 1 to 64 characters.
    **Default Value**
    N/A
  --alarm_notifications.[N].notification_list.[N]
    optional    array<string>    body    **Definition**
    URN of the SMN topic linked to a notification group or recipient.
    **Constraints**
    N/A
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
    **Default Value**
    N/A
  --alarm_notifications.[N].type
    optional    string    body    **Definition**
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
  --effective_timezone
    optional    string    body    **Definition**
    Time zone, for example, **GMT-08:00**, **GMT+08:00**, or **GMT+0:00**.
    **Constraints**
    N/A
    **Range**
    1 to 16 characters
    **Default Value**
    N/A
  --enabled_alarm_ids.[N]
    optional    array<string>    body    **Definition**
    Alarm rule ID.
    **Constraints**
    ^al[a-zA-Z0-9]{22}$
    **Range**
    The value must start with **al** and can only contain letters and digits.
    **Default Value**
    N/A
  --is_reset
    optional    boolean    body    **Definition**
    Whether to reset the default policy of one-click monitoring.
    **Constraints**
    N/A
    **Range**
    - **true**: resets the default policy of one-click monitoring.
    - **false**: does not reset the default policy of one-click monitoring.
    **Default Value**
    true
  --notification_begin_time
    optional    string    body    **Definition**
    Time when alarm notifications were enabled. Example: **00:00**
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can only contain digits and colons (:).
    **Default Value**
    N/A
  --notification_end_time
    optional    string    body    **Definition**
    Time when alarm notifications were disabled. Example: **08:00**
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can only contain digits and colons (:).
    **Default Value**
    N/A
  --notification_manner
    optional    string    body    **Definition**
    Notification method.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **NOTIFICATION_GROUP**: notification groups.
    - **TOPIC_SUBSCRIPTION**: topic subscriptions.
    - **NOTIFICATION_POLICY**: notification policies.
    **Default Value**
    N/A
  --notification_policy_ids.[N]
    optional    array<string>    body    **Definition**
    Notification policy ID.
    **Constraints**
    N/A
    **Range**
    The value allows 2 to 64 characters and can contain only letters, digits, and hyphens (-).
    **Default Value**
    N/A
  --ok_notifications.[N].notification_list.[N]
    optional    array<string>    body    **Definition**
    URN of the SMN topic linked to a notification group or recipient.
    **Constraints**
    N/A
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
    **Default Value**
    N/A
  --ok_notifications.[N].type
    optional    string    body    **Definition**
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
  --one_click_update_alarms.[N].alarm_id
    optional    string    body    **Definition**
    Alarm rule ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **al** and is followed by 22 characters that may include letters, digits, or a combination of both.
    **Default Value**
    N/A
  --one_click_update_alarms.[N].alarm_notifications.[N].notification_list.[N]
    optional    array<string>    body    **Definition**
    URN of the SMN topic linked to a notification group or recipient.
    **Constraints**
    N/A
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
    **Default Value**
    N/A
  --one_click_update_alarms.[N].alarm_notifications.[N].type
    optional    string    body    **Definition**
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
  --one_click_update_alarms.[N].description
    optional    string    body    **Definition**
    This field has been deprecated. Alarm description.
    **Constraints**
    N/A
    **Range**
    0 to 256 characters
    **Default Value**
    N/A
  --one_click_update_alarms.[N].enabled
    optional    boolean    body    **Definition**
    Whether to enable the alarm rule.
    **Constraints**
    N/A
    **Range**
    A boolean value.
    - **true**: enabled
    - **false**: disabled
    **Default Value**
    **true**
  --one_click_update_alarms.[N].name
    optional    string    body    **Definition**
    This field has been deprecated. Alarm name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters and can only contain digits, letters, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --one_click_update_alarms.[N].namespace
    optional    string    body    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). The value can contain up to 32 characters.
    **Default Value**
    N/A
  --one_click_update_alarms.[N].notification_begin_time
    optional    string    body    **Definition**
    Time when alarm notifications were enabled. Example: **00:00**
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can only contain digits and colons (:).
    **Default Value**
    N/A
  --one_click_update_alarms.[N].notification_enabled
    optional    boolean    body    **Definition**
    Whether to enable alarm notifications. If **notification_enabled** is set to **true**, you must specify either **alarm_notifications** or **ok_notifications**.
    **Constraints**
    N/A
    **Range**
    A boolean value, which can be:
    - **true**: enabled.
    - **false**: disabled.
    **Default Value**
    true
  --one_click_update_alarms.[N].notification_end_time
    optional    string    body    **Definition**
    Time when alarm notifications were disabled. Example: **08:00**
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can only contain digits and colons (:).
    **Default Value**
    N/A
  --one_click_update_alarms.[N].notification_manner
    optional    string    body    **Definition**
    This field has been deprecated. Notification method. **NOTIFICATION_POLICY** indicates notification policies, **NOTIFICATION_GROUP** indicates notification groups, and **TOPIC_SUBSCRIPTION** indicates topic subscriptions. Whether to enable alarm notifications for one-click monitoring is determined by the outer-layer parameter **notification_manner**. The inner-layer parameter is deprecated.
    **Constraints**
    N/A
    **Range**
    The value can be **NOTIFICATION_POLICY**, **NOTIFICATION_GROUP**, or **TOPIC_SUBSCRIPTION**. It contains 1 to 64 characters.
    **Default Value**
    N/A
  --one_click_update_alarms.[N].notification_policy_ids.[N]
    optional    array<string>    body    Notification policy ID.
  --one_click_update_alarms.[N].ok_notifications.[N].notification_list.[N]
    optional    array<string>    body    **Definition**
    URN of the SMN topic linked to a notification group or recipient.
    **Constraints**
    N/A
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
    **Default Value**
    N/A
  --one_click_update_alarms.[N].ok_notifications.[N].type
    optional    string    body    **Definition**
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
  --one_click_update_alarms.[N].policies.[N].comparison_operator
    optional    string    body    **Definition**
    Threshold symbol.
    **Constraints**
    The threshold symbols for metric alarms are >, >=, <, <=, =, !=, cycle_decrease, cycle_increase, and cycle_wave. The threshold symbols for event alarms are >, >=, <, <=, =, and !=.
    **Range**
    The value can be **>**, **<**, **>=**, **<=**, **=**, **!=**, **cycle_decrease**, **cycle_increase**, or **cycle_wave**. **cycle_decrease** indicates the decrease relative to the last period. **cycle_increase** indicates the increase relative to the last period. **cycle_wave** indicates the increase or decrease relative to the last period.
    **Default Value**
    N/A
  --one_click_update_alarms.[N].policies.[N].count
    optional    integer    body    **Definition**
    Number of times that the alarm triggering conditions are met.
    **Constraints**
    N/A
    **Range**
    For event alarms, the value ranges from **1** to **180**. For metric and website alarms, the value can be **1**, **2**, **3**, **4**, **5**, **10**, **15**, **30**, **60**, **90**, **120**, or **180**.
    **Default Value**
    N/A
  --one_click_update_alarms.[N].policies.[N].dimension_name
    optional    string    body    **Definition**
    Dimension name of a resource. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg). **namespace** and **dimension_name** need to be specified for cloud product-level rules to specify the resources to which the policy applies.
    **Constraints**
    N/A
    **Range**
    A maximum of four dimensions are supported. Example: **instance_id** for single-dimension scenarios and **instance_id,disk** for multi-dimension scenarios.
    **Default Value**
    N/A
  --one_click_update_alarms.[N].policies.[N].enabled
    optional    boolean    body    **Definition**
    Whether the alarm policy is applied.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **true**: applied
    - **false**: not applied
    **Default Value**
    N/A
  --one_click_update_alarms.[N].policies.[N].filter
    optional    string    body    **Definition**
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
  --one_click_update_alarms.[N].policies.[N].hierarchical_value.critical
    optional    number    body    **Definition**
    Threshold for critical alarms.
    **Constraints**
    N/A
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **Default Value**
    N/A
  --one_click_update_alarms.[N].policies.[N].hierarchical_value.info
    optional    number    body    **Definition**
    Threshold for warnings.
    **Constraints**
    N/A
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **Default Value**
    N/A
  --one_click_update_alarms.[N].policies.[N].hierarchical_value.major
    optional    number    body    **Definition**
    Threshold for major alarms.
    **Constraints**
    N/A
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **Default Value**
    N/A
  --one_click_update_alarms.[N].policies.[N].hierarchical_value.minor
    optional    number    body    **Definition**
    Threshold for minor alarms.
    **Constraints**
    N/A
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **Default Value**
    N/A
  --one_click_update_alarms.[N].policies.[N].level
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
  --one_click_update_alarms.[N].policies.[N].metric_name
    optional    string    body    **Definition**
    Metric name of a resource. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It allows 1 to 96 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency.
    **Default Value**
    N/A
  --one_click_update_alarms.[N].policies.[N].namespace
    optional    string    body    **Definition**
    **namespace** and **dimension_name** need to be specified for cloud product-level rules. This is to specify the resources that the policies apply to. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). The value can contain up to 32 characters.
    **Default Value**
    N/A
  --one_click_update_alarms.[N].policies.[N].period
    optional    integer    body    **Definition**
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
  --one_click_update_alarms.[N].policies.[N].suppress_duration
    optional    integer    body    **Definition**
    Alarm suppression duration, in seconds. This parameter corresponds to the last field in the alarm policy when you create an alarm rule. This field is used to mitigate frequent alarm occurrences.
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
  --one_click_update_alarms.[N].policies.[N].unit
    optional    string    body    **Definition**
    Data unit.
    **Constraints**
    N/A
    **Range**
    [0,32]
    **Default Value**
    N/A
  --one_click_update_alarms.[N].policies.[N].value
    optional    number    body    **Definition**
    Alarm threshold. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    If there is only one threshold, **value** and **alarm_level** are used in pairs. If there are both **hierarchical_value** and **value**, **hierarchical_value** is used.
    **Range**
    **-1.7976931348623157e+108** to **1.7976931348623157e+108**
    **Default Value**
    N/A
  --one_click_update_alarms.[N].resources.[N].[N].name
    optional    string    body    **Definition**
    Dimension name of a resource. For example, the dimension of an ECS is **instance_id**. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It can contain 1 to 32 characters.
    **Default Value**
    N/A
  --one_click_update_alarms.[N].resources.[N].[N].value
    optional    string    body    **Definition**
    Resource dimension value, which is an instance ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
    **Constraints**
    N/A
    **Range**
    1 to 256 characters
    **Default Value**
    N/A
  --one_click_update_alarms.[N].type
    optional    string    body    **Definition**
    This field has been deprecated. Alarm rule type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **ALL_INSTANCE**: alarms for all resources
    - **RESOURCE_GROUP**: alarms for resource groups
    - **MULTI_INSTANCE**: alarms for specified resources
    - **EVENT.SYS**: system event alarms
    - - **EVENT.CUSTOM**: custom event alarms
    - **DNSHealthCheck**: health check alarms
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES CreateOneClickAlarm/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES CreateOneClickAlarm/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_notifications": [
      {
        "notification_list": [
          {}
        ],
        "type": "notification"
      }
    ],
    "dimension_names": {
      "event": [
        {}
      ],
      "metric": [
        {}
      ]
    },
    "effective_timezone": "GMT-08:00",
    "enabled_alarm_ids": [
      {}
    ],
    "is_reset": false,
    "notification_begin_time": "00:00",
    "notification_enabled": true,
    "notification_end_time": "23:59",
    "notification_manner": "NOTIFICATION_GROUP",
    "notification_policy_ids": [
      {}
    ],
    "ok_notifications": [
      {
        "notification_list": [
          {}
        ],
        "type": "notification"
      }
    ],
    "one_click_alarm_id": "o1619578505263QkW3b66yo",
    "one_click_update_alarms": [
      {
        "alarm_id": "al123232232341232132",
        "alarm_notifications": [
          {
            "notification_list": [
              {}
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
          {}
        ],
        "ok_notifications": [
          {
            "notification_list": [
              {}
            ],
            "type": "notification"
          }
        ],
        "policies": [
          {
            "comparison_operator": "\u003e=",
            "count": 5,
            "dimension_name": "instance_id,disk",
            "enabled": true,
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
            "unit": "%",
            "value": 0
          }
        ],
        "resources": [
          {
            "name": "string",
            "value": "string"
          }
        ],
        "type": "EVENT.SYS"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES CreateOneClickAlarm/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  one_click_alarm_id
    string    **Definition**
    One-click monitoring rule ID.
    **Constraints**
    N/A
    **Range**
    The value allows only letters and digits and can contain 1 to 64 characters.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "one_click_alarm_id": "o1234567890123456789012"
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
