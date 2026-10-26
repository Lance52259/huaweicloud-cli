# ListAlarmHistories

This API is used to query the alarm history.

- Service: CES (CES)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/alarm-histories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_id
    optional    string    query    **Definition**:
    Alarm rule ID.
    **Constraints**:
    N/A
    **Range**:
    The value starts with **al** and is followed by 22 characters of letters, digits, or a combination of both. It can contain a total of 24 characters.
    **Default Value**:
    N/A
  --alarm_level
    optional    integer    query    **Definition**:
    Severity of the alarm record. The value can be **1**, **2**, **3**, or **4**.
    **Constraints**:
    N/A
    **Range**:
    The value can be:
    - **1**: critical
    - **2**: major
    - **3**: minor
    - **4**: warning
    **Default Value**:
    N/A
  --alarm_name
    optional    string    query    **Definition**:
    Alarm rule name.
    **Constraints**:
    N/A
    **Range**:
    The value allows 1 to 128 characters and can only contain digits, letters, underscores (_), and hyphens (-).
    **Default Value**:
    N/A
  --alarm_status
    optional    string    query    **Definition**:
    Alarm status.
    **Constraints**:
    N/A
    **Range**:
    The value can be:
    - **ok**: normal
    - **alarm**: active
    - **insufficient_data**: insufficient data
    - **invalid**: invalid
    **Default Value**:
    N/A
  --from
    optional    string    query    **Definition**:
    Start time of a time range used for filtering traces by time (including the time the traces were imported). The value is a timestamp.
    **Constraints**:
    N/A
    **Range**:
    1 to 13 characters
    **Default Value**:
    N/A
  --group_id
    optional    string    query    **Definition**:
    Information about the group that the current resource belongs to.
    **Constraints**:
    N/A
    **Range**:
    The value starts with **rg** and is followed by 22 characters of letters, digits, or a combination of both. It can contain a total of 24 characters.
    **Default Value**:
    N/A
  --limit
    optional    string    query    **Definition**:
    Maximum number of records being queried.
    **Constraints**:
    N/A
    **Range**:
    [1,100]
    **Default Value**:
    100
  --namespace
    optional    string    query    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format and allows 3 to 32 characters. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_).
    **Default Value**
    N/A
  --start
    optional    string    query    **Definition**:
    Start position for pagination query, indicating the sequence number of the data record where the query starts.
    **Constraints**:
    N/A
    **Range**:
    An integer greater than or equal to **0**
    **Default Value**:
    0
  --to
    optional    string    query    **Definition**:
    End time of a time range used for filtering traces by time (including the time the traces were imported). The value is a timestamp.
    **Constraints**:
    N/A
    **Range**:
    1 to 13 characters
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListAlarmHistories/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListAlarmHistories/v1 --skeleton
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
    "alarm_level": 1,
    "alarm_name": "value",
    "alarm_status": "value",
    "from": "value",
    "group_id": "value",
    "limit": "value",
    "namespace": "value",
    "start": "value",
    "to": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListAlarmHistories/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  alarm_histories.[N].alarm_id
    string    **Definition**:
    Alarm rule ID, for example, **al1603131199286dzxpqK3Ez**.
    **Range**:
    24 characters
  alarm_histories.[N].alarm_name
    string    **Definition**:
    Alarm rule name, for example, **alarm-test01**.
    **Range**:
    1 to 128 characters
  alarm_histories.[N].alarm_description
    string    **Definition**:
    Alarm rule description.
    **Range**:
    0 to 256 characters
  alarm_histories.[N].metric.namespace
    string    **Definition**
    Service namespace, for example, the namespace of ECS is **SYS.ECS**.
    For details about service namespaces, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the format of service.item, where **service** and **item** are separated by a period (.).
    **service** and **item** each must start with a letter. They can contain letters, digits, and underscores (_) and allow 3 to 32 characters.
    **Default Value**
    N/A
  alarm_histories.[N].metric.metric_name
    string    **Definition**
    Metric ID. For example, if the metric of an ECS is CPU usage, **metric_name** is **cpu_util**. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency. It allows 1 to 96 characters.
    **Default Value**
    N/A
  alarm_histories.[N].metric.dimensions.[N].name
    string    **Definition**
    Dimension of a resource. For example, the dimension of an ECS is **instance_id**. A maximum of four dimensions are supported. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value starts with a letter and allows 1 to 32 characters. It can contain only letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  alarm_histories.[N].metric.dimensions.[N].value
    string    **Definition**
    Resource dimension value, which is an instance ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
    **Constraints**
    N/A
    **Range**
    1 to 256 characters
    **Default Value**
    N/A
  alarm_histories.[N].condition.comparison_operator
    string    **Definition**
    Threshold symbol.
    **Range**
    The value can be **>**, **<**, **>=**, **<=**, **=**, **!=**, **cycle_decrease**, **cycle_increase**, or **cycle_wave**. **cycle_decrease** indicates the decrease relative to the last period. **cycle_increase** indicates the increase relative to the last period. **cycle_wave** indicates the increase or decrease relative to the last period.
  alarm_histories.[N].condition.count
    integer    **Definition**
    Number of consecutive times that an alarm is triggered.
    **Range**
    An integer ranging from 1 to 5.
  alarm_histories.[N].condition.filter
    string    **Definition**
    Data aggregation method.
    **Range**
    The value can be:
    - **average**: average value
    - **variance**
    - **min**: minimum value
    - **max**: maximum value
    - **sum**
  alarm_histories.[N].condition.period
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
  alarm_histories.[N].condition.unit
    string    **Definition**
    Data unit.
    **Range**
    0 to 32 characters
  alarm_histories.[N].condition.value
    number    **Definition**
    Alarm threshold. For detailed thresholds, see the value range of each metric in the appendix. For example, you can set ECS **cpu_util** in [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg) to **80**.
    **Range**
    **-1.7976931348623157e+108** to **1.7976931348623157e+108**
  alarm_histories.[N].condition.suppress_duration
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
  alarm_histories.[N].alarm_level
    integer    **Definition**:
    Alarm severity.
    **Range**:
    The value can be:
    - **1**: critical
    - **2**: major
    - **3**: minor
    - **4**: warning
  alarm_histories.[N].alarm_type
    string    **Definition**:
    Alarm rule type.
    **Range**:
    The value can be:
    - **ALL_INSTANCE**: alarms for metrics of all resources
    - **RESOURCE_GROUP**: alarms for metrics of resources in a resource group
    - **MULTI_INSTANCE**: alarm for metrics of specified resources
    - **EVENT.SYS**: system event alarms
    - **EVENT.CUSTOM**: custom event alarms
    - **DNSHealthCheck**: health check alarms
  alarm_histories.[N].alarm_enabled
    boolean    **Definition**:
    Whether the alarm rule is enabled.
    **Range**:
    The value can be:
    - **true**: enabled
    - **false**: disabled
  alarm_histories.[N].alarm_action_enabled
    boolean    **Definition**:
    Whether to send notifications.
    **Range**:
    The value can be:
    - **true**: Notifications will be sent.
    - **false**: Notifications will not be sent.
  alarm_histories.[N].alarm_actions.[N].[N].type
    string    **Definition**
    Alarm notification type.
    **Range**
    - **notification**: notification groups or topic subscriptions.
    - **autoscaling**: AS notifications. This value is used only for AS.
  alarm_histories.[N].alarm_actions.[N].[N].notificationList.[N]
    array<string>    **Definition**
    Recipient ID.
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
  alarm_histories.[N].ok_actions.[N].[N].type
    string    **Definition**
    Alarm notification type.
    **Range**
    - **notification**: notification groups or topic subscriptions.
    - **autoscaling**: AS notifications. This value is used only for AS.
  alarm_histories.[N].ok_actions.[N].[N].notificationList.[N]
    array<string>    **Definition**
    Recipient ID.
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
  alarm_histories.[N].insufficientdata_actions.[N].[N].type
    string    **Definition**
    Alarm notification type.
    **Range**
    - **notification**: notification groups or topic subscriptions.
    - **autoscaling**: AS notifications. This value is used only for AS.
  alarm_histories.[N].insufficientdata_actions.[N].[N].notificationList.[N]
    array<string>    **Definition**
    Recipient ID.
    **Range**
    The value can only contain letters, digits, hyphens (-), underscores (_), and colons (:).
  alarm_histories.[N].update_time
    integer    **Definition**:
    Time when the alarm status changed. The value is a UNIX timestamp in milliseconds, for example, **1603131199000**.
    **Range**:
    N/A
  alarm_histories.[N].enterprise_project_id
    string    **Definition**:
    Enterprise project ID.
    **Range**:
    The value allows 36 characters. It can only contain lowercase letters, digits, hyphens (-), and underscores (_). You can customize an enterprise project ID. The value can also be **0** (default enterprise project ID) or **all_granted_eps** (all enterprise project IDs).
  alarm_histories.[N].trigger_time
    integer    **Definition**:
    Time when the monitoring data of the alarm history was reported. The value is a UNIX timestamp in milliseconds, for example, **1603131199469**.
    **Range**:
    N/A
  alarm_histories.[N].alarm_status
    string    **Definition**
    Alarm rule status.
    **Range**
    Enumeration values:
    - **ok**: normal.
    - **alarm**: active.
    - **insufficient_data**: insufficient data.
    - **invalid**: invalid.
  alarm_histories.[N].datapoints.[N].time
    integer    **Definition**
    Time when the monitoring data of the alarm history is reported. It is a UNIX timestamp in milliseconds, for example, **1603131028000**.
    **Range**:
    N/A
  alarm_histories.[N].datapoints.[N].value
    number    **Definition**
    Resource monitoring data of the alarm history at a specific time point, for example, **7.019**.
    **Range**
    For detailed thresholds, see the value range of each metric in the appendix. For example, you can set ECS **cpu_util** in [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg) to **80**. The value ranges from **0** to **1.7976931348623157e+108**.
  alarm_histories.[N].additional_info.resource_id
    string    **Definition**
    Resource ID corresponding to the alarm history, for example, **22d98f6c-16d2-4c2d-b424-50e79d82838f**.
    **Range**:
    Max. 128 characters
  alarm_histories.[N].additional_info.resource_name
    string    **Definition**
    Resource name corresponding to the alarm history, for example, **ECS-Test01**.
    **Range**:
    Max. 128 characters
  alarm_histories.[N].additional_info.event_id
    string    **Definition**
    ID of the event in the alarm record, for example, **ev16031292300990kKN8p17J**.
    **Range**:
    24 characters
  alarm_histories.[N].notification_manner
    string    **Definition**
    Notification method.
    **Range**:
    The value can be:
    - **NOTIFICATION_POLICY**: notification policies
    - **NOTIFICATION_GROUP**: notification groups
    - **TOPIC_SUBSCRIPTION**: topic subscriptions
  meta_data.total
    integer    **Definition**
    Total number of returned alarm history records.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_histories": [
    {
      "additional_info": {
        "event_id": "",
        "resource_id": "",
        "resource_name": ""
      },
      "alarm_action_enabled": false,
      "alarm_actions": [],
      "alarm_description": "",
      "alarm_enabled": false,
      "alarm_id": "al1604473987569z6n6nkpm1",
      "alarm_level": 2,
      "alarm_name": "TC_CES_FunctionBaseline_Alarm_008",
      "alarm_status": "alarm",
      "alarm_type": "",
      "condition": {
        "comparison_operator": "\u003e=",
        "count": 3,
        "filter": "average",
        "period": 1,
        "value": 0
      },
      "datapoints": [
        {
          "time": 1604473860000,
          "value": 0
        },
        {
          "time": 1604473800000,
          "value": 0
        },
        {
          "time": 1604473740000,
          "value": 0
        }
      ],
      "enterprise_project_id": "0",
      "insufficientdata_actions": [],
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
      "ok_actions": [],
      "trigger_time": 1604473987607,
      "update_time": 1604473988000
    }
  ],
  "meta_data": {
    "total": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
