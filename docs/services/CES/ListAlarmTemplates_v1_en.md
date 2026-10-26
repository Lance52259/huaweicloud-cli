# ListAlarmTemplates

This API is used to query custom alarm templates.

- Service: CES (CES)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/alarm-template`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarmTemplateId
    optional    string    query    **Definition**
    ID of the custom alarm template, for example, **at1603330892378wkDm77y6B**.
    **Constraints**
    N/A
    **Range**
    The value starts with **at** and allows a maximum of 64 characters. It can contain letters and digits.
    **Default Value**
    N/A
  --dname
    optional    string    query    **Definition**
    Resource dimension in the custom alarm template. For example, the ECS dimension is **instance_id**. For the metric dimensions of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 131 characters and can contain only letters, digit, and underscores (_).
    **Default Value**
    N/A
  --limit
    optional    string    query    **Definition**
    Maximum number of records that can be queried at a time. The value range is (0,100] and the default value is **100**. This parameter is used to limit the number of search results.
    **Constraints**
    N/A
    **Range**
    The value is an integer from **1** to **100**.
    **Default Value**
    N/A
  --namespace
    optional    string    query    **Definition**
    Resource type in the custom alarm template, that is, namespace. For example, the namespace of an ECS is **SYS.ECS**. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us.api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
    **Default Value**
    N/A
  --start
    optional    string    query    **Definition**
    Pagination start position. The value is the ID of an alarm template, for example, **at1603330892378wkDm77y6B**.
    **Constraints**
    N/A
    **Range**
    The value starts with **at** and allows a maximum of 64 characters. It can contain letters and digits.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListAlarmTemplates/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListAlarmTemplates/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alarmTemplateId": "value",
    "dname": "value",
    "limit": "value",
    "namespace": "value",
    "start": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListAlarmTemplates/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  alarm_templates.[N].template_name
    string    **Definition**
    Name of a custom alarm template.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 256 characters. It must start with a letter and can contain letters, digits, underscores (_), and hyphens (-). Example: **alarmTemplate-Test01**
    **Default Value**
    N/A
  alarm_templates.[N].template_description
    string    **Definition**
    Supplementary information about the custom alarm template.
    **Constraints**
    N/A
    **Range**
    0 to 256 characters.
    **Default Value**
    An empty string.
  alarm_templates.[N].namespace
    string    **Definition**
    Service namespace, which is the resource type selected when you create a custom alarm template. For example, the ECS namespace is **SYS.ECS**. For details about the namespace of each service, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
    **Default Value**
    N/A
  alarm_templates.[N].dimension_name
    string    **Definition**
    Metric dimension corresponding to the resource type. If the ECS resource type is selected, the value of **dimension_name** is **instance_id**. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter. Each dimension allows a maximum of 32 characters and can only contain digits, letters, underscores (_), and hyphens (-). Multiple dimensions are separated by commas (,). A maximum of four dimensions are supported. A maximum of 131 characters are allowed. Example: **instance_id** for single-dimension scenarios and **instance_id,disk** for multi-dimension scenarios.
    **Default Value**
    N/A
  alarm_templates.[N].template_items.[N].metric_name
    string    **Definition**
    Metric added to the alarm template. For example, you can add an ECS metric **cpu_util**. For details about the metric names of each service, see their documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    1 to 64 characters.
    **Default Value**
    N/A
  alarm_templates.[N].template_items.[N].condition.comparison_operator
    string    **Definition**
    Threshold symbol.
    **Constraints**
    The threshold symbols for metric alarms are >, >=, <, <=, =, !=, cycle_decrease, cycle_increase, and cycle_wave. The threshold symbols for event alarms are >, >=, <, <=, =, and !=.
    **Range**
    The value can be **>**, **<**, **>=**, **<=**, **=**, **!=**, **cycle_decrease**, **cycle_increase**, or **cycle_wave**. **cycle_decrease** indicates the decrease relative to the last period. **cycle_increase** indicates the increase relative to the last period. **cycle_wave** indicates the increase or decrease relative to the last period.
  alarm_templates.[N].template_items.[N].condition.count
    integer    **Definition**
    Number of consecutive times that an alarm is triggered.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 1 to 5.
    **Default Value**
    N/A
  alarm_templates.[N].template_items.[N].condition.filter
    string    **Definition**
    Data aggregation method.
    **Constraints**
    When **period** is set to **1** (original value), the **filter** field does not take effect. The default value of **filter** is **average**. The **filter** parameter takes effect only when **period** is greater than **1**.
    **Range**
    The value can be:
    - **average**
    - **variance**
    - **min**: minimum value.
    - **max**: maximum value.
    - **sum**
    **Default Value**
    N/A
  alarm_templates.[N].template_items.[N].condition.period
    integer    **Definition**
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
  alarm_templates.[N].template_items.[N].condition.unit
    string    **Definition**
    Data unit.
    **Constraints**
    N/A
    **Range**
    0 to 32 characters
    **Default Value**
    N/A
  alarm_templates.[N].template_items.[N].condition.value
    number    **Definition**
    Alarm threshold. For detailed thresholds, see the value range of each metric in the appendix. For example, you can set ECS **cpu_util** in [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg) to **80**.
    **Constraints**
    If there is only one threshold, **value** and **alarm_level** are used in pairs. If there are both **hierarchical_value** and **value**, **hierarchical_value** is used.
    **Range**
    **-1.7976931348623157e+108** to **1.7976931348623157e+108**
    **Default Value**
    N/A
  alarm_templates.[N].template_items.[N].condition.suppress_duration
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
  alarm_templates.[N].template_items.[N].alarm_level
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
    N/A
  alarm_templates.[N].template_id
    string    **Definition**
    ID of the custom alarm template, for example, **at1603330892378wkDm77y6B**.
    **Constraints**
    N/A
    **Range**
    The value starts with **at** and allows a maximum of 64 characters. It can contain letters and digits.
    **Default Value**
    N/A
  meta_data.count
    integer    **Definition**
    Number of records that can be returned.
    **Constraints**
    N/A
    **Range**
    [0,2147483647]
    **Default Value**
    N/A
  meta_data.total
    integer    **Definition**
    Total number of records.
    **Constraints**
    N/A
    **Range**
    [0,2147483647]
    **Default Value**
    N/A
  meta_data.marker
    string    **Definition**
    Start of the next page, which is used for pagination.
    **Constraints**
    N/A
    **Range**
    [1,9999]
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_templates": [
    {
      "dimension_name": "instance_id",
      "namespace": "SYS.ECS",
      "template_description": "This API is used to create a custom alarm template.",
      "template_id": "at1604474818207Jo7o7R4Nj",
      "template_items": [
        {
          "alarm_level": 2,
          "condition": {
            "comparison_operator": "\u003e=",
            "count": 3,
            "filter": "average",
            "period": 1,
            "suppress_duration": 300,
            "unit": "%",
            "value": 90
          },
          "metric_name": "cpu_util"
        },
        {
          "alarm_level": 2,
          "condition": {
            "comparison_operator": "\u003e=",
            "count": 3,
            "filter": "average",
            "period": 1,
            "suppress_duration": 600,
            "unit": "%",
            "value": 90
          },
          "metric_name": "mem_util"
        }
      ],
      "template_name": "alarmTemplate-Test01"
    }
  ],
  "meta_data": {
    "count": 1,
    "marker": "",
    "total": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
