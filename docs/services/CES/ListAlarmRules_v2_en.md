# ListAlarmRules

This API is used to query the alarm rule list.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/alarms`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_id
    optional    string    query    **Definition**
    Alarm rule ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **al** and is followed by 22 characters of letters, digits, or a combination of both.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    The value allows 36 characters. It can only contain lowercase letters, digits, hyphens (-), and underscores (_). You can customize an enterprise project ID. The value can also be **0** (default enterprise project ID) or **all_granted_eps** (all enterprise project IDs).
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    [1,100]          
    **Default Value**
    10
  --name
    optional    string    query    **Definition**
    Alarm rule name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters and can only contain letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --namespace
    optional    string    query    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain up to 32 characters.
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Pagination offset.
    **Constraints**
    N/A
    **Range**
    [0,10,000]
    **Default Value**
    **0**
  --product_name
    optional    string    query    **Definition**
    Name of the cloud product that the resource belongs to. Generally, the value format is *Service namespace,First-level dimension of the service*, for example, **SYS.ECS,instance_id**.
    **Constraints**
    N/A
    **Range**
    0 to 128 characters.
    **Default Value**
    N/A
  --resource_id
    optional    string    query    **Definition**
    ID of a resource in an alarm rule.
    **Constraints**
    N/A
    **Range**
    If the resource has multiple dimensions, the resource IDs are sorted in ascending alphabetical order and separated by commas (,). The value can contain 0 to 700 characters.
    **Default Value**
    N/A
  --resource_level
    optional    string    query    **Definition**
    Resource level of the alarm rule to create. The value **product** indicates the cloud product type. An empty value or the value **dimension** indicates the specific dimension type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **product**: cloud product.
    - **dimension**: specific dimension.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListAlarmRules/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListAlarmRules/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alarm_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "name": "value",
    "namespace": "value",
    "offset": 1,
    "product_name": "value",
    "resource_id": "value",
    "resource_level": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListAlarmRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  alarms.[N].alarm_id
    string    **Definition**
    Alarm rule ID. Example: **al123232232341232132**
    **Range**
    The value starts with **al** and is followed by 22 characters of letters, digits, or a combination of both. It contains 24 characters.
  alarms.[N].name
    string    **Definition**
    Alarm rule name.
    **Range**
    The value allows 1 to 128 characters and can only contain letters, digits, underscores (_), and hyphens (-).
  alarms.[N].description
    string    **Definition**
    Alarm description.
    **Range**
    [0,256]
  alarms.[N].namespace
    string    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). The value can contain up to 32 characters.
  alarms.[N].policies.[N].metric_name
    string    **Definition**
    Metric name of a resource. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It allows 1 to 96 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency.
  alarms.[N].policies.[N].period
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
  alarms.[N].policies.[N].filter
    string    **Definition**
    Aggregation method.
    **Range**
    - **average**
    - **variance**
    - **min**: minimum value.
    - **max**: maximum value.
    - **sum**
  alarms.[N].policies.[N].comparison_operator
    string    **Definition**
    Threshold symbol.
    **Range**
    The value can be **>**, **<**, **>=**, **<=**, **=**, **!=**, **cycle_decrease**, **cycle_increase**, or **cycle_wave**. **cycle_decrease** indicates the decrease relative to the last period; **cycle_increase** indicates the increase relative to the last period; **cycle_wave** indicates the increase or decrease relative to the last period.
  alarms.[N].policies.[N].value
    number    **Definition**
    Alarm threshold. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    **-1.7976931348623157e+108** to **1.7976931348623157e+108**
  alarms.[N].policies.[N].hierarchical_value.critical
    number    **Definition**
    Threshold for critical alarms.
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  alarms.[N].policies.[N].hierarchical_value.major
    number    **Definition**
    Threshold for major alarms.
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  alarms.[N].policies.[N].hierarchical_value.minor
    number    **Definition**
    Threshold for minor alarms.
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  alarms.[N].policies.[N].hierarchical_value.info
    number    **Definition**
    Threshold for warnings.
    **Range**
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  alarms.[N].policies.[N].unit
    string    **Definition**
    Data unit.
    **Range**
    [0,32]
  alarms.[N].policies.[N].count
    integer    **Definition**
    Number of times that the alarm triggering conditions are met.
    **Range**
    For event alarms, the value ranges from **1** to **180**. For metric and website alarms, the value can be **1**, **2**, **3**, **4**, **5**, **10**, **15**, **30**, **60**, **90**, **120**, or **180**.
  alarms.[N].policies.[N].suppress_duration
    integer    **Definition**
    Alarm suppression duration, in seconds. This parameter corresponds to the last field in the alarm policy when you create an alarm rule. This field is used to mitigate frequent alarm occurrences.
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
  alarms.[N].policies.[N].level
    integer    **Definition**
    Alarm severity.
    **Range**
    The value can be:
    - **1**: critical.
    - **2**: major.
    - **3**: minor.
    - **4**: warning.
  alarms.[N].policies.[N].namespace
    string    **Definition**
    **namespace** and **dimension_name** need to be specified for cloud product-level rules. This is to specify the resources that the policies apply to. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). The value can contain up to 32 characters.
  alarms.[N].policies.[N].dimension_name
    string    **Definition**
    Dimension name of a resource. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg). **namespace** and **dimension_name** need to be specified for cloud product-level rules to specify the resources to which the policy applies.
    **Range**
    A maximum of four dimensions are supported. Example: **instance_id** for single-dimension scenarios and **instance_id,disk** for multi-dimension scenarios.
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
    **Range**
    The value can be:
    - **ALL_INSTANCE**: The alarm rule is created for all resources.
    - **RESOURCE_GROUP**: The alarm rule is created for resource groups.
    - **MULTI_INSTANCE**: The alarm rule is created for specific resources.
    - **EVENT.SYS**: The alarm rule is created for system events.
    - - **EVENT.CUSTOM**: The alarm rule is created for custom events.
    - **DNSHealthCheck**: The alarm rule is created for health check.
  alarms.[N].enabled
    boolean    **Definition**
    Whether to enable the alarm rule.
    **Range**
    A boolean value.
    - **true**: enabled
    - **false**: disabled
  alarms.[N].notification_enabled
    boolean    **Definition**
    Whether to enable alarm notifications.
    **Range**
    A boolean value.
    - **true**: enabled
    - **false**: disabled
  alarms.[N].alarm_notifications.[N].type
    string    **Definition**
    Notification type.
    **Range**
    The value can be:
    - **notification**: notification groups or topic subscriptions
    - **contact**: cloud account contacts
    - **contactGroup**: notification groups (deprecated)
    - **autoscaling**: AS notifications. It is used only in AS and is not recommended.
    - **groupwatch**: deprecated
    - **ecsRecovery**: deprecated
    - **iecAction**: deprecated
  alarms.[N].alarm_notifications.[N].notification_list.[N]
    array<string>    **Definition**
    URN of the SMN topic linked to a notification group or recipient.
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
  alarms.[N].ok_notifications.[N].type
    string    **Definition**
    Notification type.
    **Range**
    The value can be:
    - **notification**: notification groups or topic subscriptions
    - **contact**: cloud account contacts
    - **contactGroup**: notification groups (deprecated)
    - **autoscaling**: AS notifications. It is used only in AS and is not recommended.
    - **groupwatch**: deprecated
    - **ecsRecovery**: deprecated
    - **iecAction**: deprecated
  alarms.[N].ok_notifications.[N].notification_list.[N]
    array<string>    **Definition**
    URN of the SMN topic linked to a notification group or recipient.
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
  alarms.[N].notification_begin_time
    string    **Definition**
    Time when alarm notifications were enabled. Example: **00:00**
    **Range**
    The value allows 1 to 64 characters and can only contain digits and colons (:).
  alarms.[N].notification_end_time
    string    **Definition**
    Time when alarm notifications were disabled. Example: **08:00**
    **Range**
    The value allows 1 to 64 characters and can only contain digits and colons (:).
  alarms.[N].effective_timezone
    string    **Definition**
    Time zone, for example, **GMT-08:00**, **GMT+08:00**, or **GMT+0:00**.
    **Range**
    1 to 16 characters
  alarms.[N].enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    **Range**
    The value can only contain lowercase letters, digits, and hyphens (-). **0** indicates the ID of the default enterprise project.
  alarms.[N].alarm_template_id
    string    **Definition**
    ID of the alarm template associated with the alarm rule.
    **Range**
    The value starts with **at** and allows 2 to 64 characters. It can only contain letters and digits.
  alarms.[N].product_name
    string    **Definition**
    Name of a cloud product when the resource level is cloud product. Generally, the value format is *Service namespace,First-level dimension of the service*, for example, **SYS.ECS,instance_id**.
    **Range**
    0 to 128 characters.
  alarms.[N].resource_level
    string    **Definition**
    Resource level.
    **Range**
    The value can be:
    - **product**: cloud product.
    - **dimension**: specific dimension.
  alarms.[N].tags.[N].key
    string    **Definition**
    Tag name.
    **Range**
    1 to 128 Unicode characters.
  alarms.[N].tags.[N].value
    string    **Definition**
    Tag value.
    **Range**
    0 to 255 Unicode characters.
  count
    integer    **Definition**
    Total number of alarm rules.
    **Range**
    [0,10000]
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarms": [
    {
      "alarm_id": "al16558829757444BVVxr999",
      "alarm_notifications": [
        {
          "notification_list": [
            "urn:smn:xxx:xxx70e7359:topic_xxx"
          ],
          "type": "notification"
        }
      ],
      "description": "",
      "enabled": true,
      "enterprise_project_id": "0",
      "name": "alarm01",
      "namespace": "SYS.ECS",
      "notification_begin_time": "00:00",
      "notification_enabled": true,
      "notification_end_time": "23:59",
      "ok_notifications": [
        {
          "notification_list": [
            "urn:smn:xxx:xxx70e7359:topic_xxx"
          ],
          "type": "notification"
        }
      ],
      "policies": [
        {
          "comparison_operator": "\u003e",
          "count": 3,
          "filter": "average",
          "level": 2,
          "metric_name": "disk_device_read_bytes_rate",
          "period": 1,
          "suppress_duration": 10800,
          "unit": "byte/s",
          "value": 75
        }
      ],
      "resources": [
        {
          "dimensions": [
            {
              "name": "disk_name"
            }
          ]
        }
      ],
      "tags": [
        {
          "key": "Usage",
          "value": "project1"
        }
      ],
      "type": "ALL_INSTANCE"
    }
  ],
  "count": 1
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
