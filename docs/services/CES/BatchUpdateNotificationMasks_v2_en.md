# BatchUpdateNotificationMasks

This API is used to create alarm masking rules in batches.

- Service: CES (CES)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/notification-masks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --mask_type
    required    string    body    **Definition**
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
    The value can be:
    - **ALARM_RULE**: by alarm rule.
    - **RESOURCE**: by resource.
    - **RESOURCE_POLICY_NOTIFICATION**: by alarm policy.
    - **RESOURCE_POLICY_ALARM**: (discarded and not recommended) by alarm policy.
    - **EVENT.SYS**: by event.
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
  --end_date
    optional    string    body    **Definition**
    Masking end date.
    **Constraints**
    N/A
    **Range**
    The value contains 10 characters and is in the yyyy-MM-dd format.
    **Default Value**
    N/A
  --end_time
    optional    string    body    **Definition**
    Masking end time.
    **Constraints**
    N/A
    **Range**
    The value contains eight characters in the HH:mm:ss format.
    **Default Value**
    N/A
  --mask_name
    optional    string    body    **Definition**
    Masking rule name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters. It can only contain letters, digits, hyphens (-), and underscores (_).
    **Default Value**
    N/A
  --metric_names.[N]
    optional    array<string>    body    **Definition**
    Metric name of a resource. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It allows 1 to 96 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency.
    **Default Value**
    N/A
  --product_metrics.[N].dimension_name
    optional    string    body    **Definition**
    Resource dimension information when the masking rule is applied by cloud product.
    **Constraints**
    N/A
    **Range**
    The value contains up to 128 characters. Multiple dimensions are separated by commas (,).
    **Default Value**
    N/A
  --product_metrics.[N].metric_name
    optional    string    body    **Definition**
    Metric name of a resource. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It allows 1 to 96 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency.
    **Default Value**
    N/A
  --product_name
    optional    string    body    **Definition**
    [CTC and CMCC do not support this parameter. ](tag:ctc,cmcc)Name of a cloud product when the resource level is cloud product.
    **Constraints**
    N/A
    **Range**
    0 to 128 characters.
    **Default Value**
    N/A
  --resource_level
    optional    string    body    **Definition**
    [CTC and CMCC do not support this parameter. ](tag:ctc,cmcc)Resource level.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **product**: cloud product.
    - **dimension**: specific dimension.
    **Default Value**
    N/A
  --resources.[N].dimensions.[N].name
    optional    string    body    **Definition**
    Dimension of a resource. For example, the dimension of an ECS is **instance_id**. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value starts with a letter and allows 1 to 32 characters. It can contain only letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --resources.[N].dimensions.[N].value
    optional    string    body    **Definition**
    Resource dimension value, which is an instance ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
    **Constraints**
    N/A
    **Range**
    1 to 256 characters
    **Default Value**
    N/A
  --resources.[N].namespace
    optional    string    body    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
    **Default Value**
    N/A
  --start_date
    optional    string    body    **Definition**
    Masking start date.
    **Constraints**
    N/A
    **Range**
    The value contains 10 characters and is in the yyyy-MM-dd format.
    **Default Value**
    N/A
  --start_time
    optional    string    body    **Definition**
    Masking start time.
    **Constraints**
    N/A
    **Range**
    The value contains eight characters in the HH:mm:ss format.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES BatchUpdateNotificationMasks/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES BatchUpdateNotificationMasks/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "effective_timezone": "GMT-08:00",
    "end_date": "yyyy-MM-dd",
    "end_time": "HH:mm:ss",
    "mask_name": "mn_test",
    "mask_type": "START_END_TIME",
    "metric_names": [
      {}
    ],
    "product_metrics": [
      {
        "dimension_name": "string",
        "metric_name": "cpu_util"
      }
    ],
    "product_name": "string",
    "relation_ids": [
      {}
    ],
    "relation_type": "ALARM_RULE",
    "resource_level": "dimension",
    "resources": [
      {
        "dimensions": [
          {
            "name": "instance_id",
            "value": "4270ff17-aba3-4138-89fa-820594c39755"
          }
        ],
        "namespace": "SYS.ECS"
      }
    ],
    "start_date": "yyyy-MM-dd",
    "start_time": "HH:mm:ss"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES BatchUpdateNotificationMasks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  relation_ids.[N]
    array<string>    **Definition**
    Association ID.
    **Range**
    The value can be an alarm rule ID or alarm policy ID. It allows 1 to 64 characters and can only contain letters, digits, and hyphens (-).
  notification_mask_id
    string    **Definition**
    Masking rule ID.
    **Range**
    The value starts with **nm** and is followed by up to 62 characters of letters, digits, or a combination of both.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "notification_mask_id": "nm123232232341232132",
  "relation_ids": [
    "al123232232341232132"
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
