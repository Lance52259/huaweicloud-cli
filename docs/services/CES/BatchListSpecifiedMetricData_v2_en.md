# BatchListSpecifiedMetricData

This API is used to query metric data in batches.

- Service: CES (CES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/batch-query-metric-data`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --metric_dimension
    required    string    body    **Definition**
    Resource dimension information. Multiple dimensions are separated by commas (,).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain digits, letters, underscores (_), hyphens (-), and commas (,). Each dimension must start with a letter and allows 1 to 32 characters. Multiple dimensions are separated by commas (,).
    **Default Value**
    N/A
  --metric_name
    required    string    body    **Definition**
    Metric name of a resource. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It allows 1 to 64 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency.
    **Default Value**
    N/A
  --namespace
    required    string    body    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
    **Default Value**
    N/A
  --from
    optional    integer    body    **Definition**
    Start time for querying monitoring data. The value is a timestamp in milliseconds.
    **Constraints**
    **from** must be earlier than **to**, and the interval between **to** and **from** must be within 5 minutes.
    **Range**
    The millisecond-level timestamp range is [1111111111111,9999999999999].
    **Default Value**
    N/A
  --limit
    optional    integer    body    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    **1** to **1000**
    **Default Value**
    **100**
  --offset
    optional    integer    body    **Definition**
    Pagination offset. The default value is **0**. It increases with each new request by the size of the **data_points** array from the last response. If the query result is empty, all metric data has been obtained.
    **Constraints**
    N/A
    **Range**
    0 to 9,999,999.
    **Default Value**
    0
  --to
    optional    integer    body    **Definition**
    End time for querying monitoring data. The value is a timestamp in milliseconds.
    **Constraints**
    **from** must be earlier than **to**, and the interval between **to** and **from** must be within 5 minutes.
    **Range**
    The millisecond-level timestamp range is [1111111111111,9999999999999].
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES BatchListSpecifiedMetricData/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES BatchListSpecifiedMetricData/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "from": 1732071600000,
    "limit": 0,
    "metric_dimension": "instance_id,disk",
    "metric_name": "cpu_usage",
    "namespace": "AGT.ECS",
    "offset": 0,
    "to": 1732071900000
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES BatchListSpecifiedMetricData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  namespace
    string    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
  metric_name
    string    **Definition**
    Metric name of a resource. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). It allows 1 to 96 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency.
  metric_dimension
    string    **Definition**
    Resource dimensions. Multiple dimensions are separated by commas (,).
    **Range**
    The value must start with a letter and can only contain digits, letters, underscores (_), hyphens (-), and commas (,). Each dimension must start with a letter and allows 1 to 32 characters. Multiple dimensions are separated by commas (,).
  data_points.[N].dimensions.[N].name
    string    **Definition**
    Resource dimension name.
    **Range**
    1 to 32 characters.
  data_points.[N].dimensions.[N].value
    string    **Definition**
    Resource dimension value.
    **Range**
    1 to 256 characters.
  data_points.[N].dimensions.[N].origin_value
    string    **Definition**
    Actual dimension information.
    **Range**
    The value can contain 1 to 1,024 characters.
  data_points.[N].timestamp
    integer    **Definition**
    Metric collection time.
    **Range**
    Minimum: **0**.
  data_points.[N].value
    number    **Definition**
    Metric value.
    **Range**
    N/A
  data_points.[N].unit
    string    **Definition**
    Data unit.
    **Range**
    [0,32]
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_points": [
    {
      "dimensions": [
        {
          "name": "disk",
          "origin_value": "vda",
          "value": "2e84018fc8b4484b94e89aae212fe615"
        },
        {
          "name": "instance_id",
          "value": "57259492-54c8-475c-8bff-1c3c60d9ed4e"
        }
      ],
      "timestamp": 1731574202332,
      "unit": "Byte/s",
      "value": 4232.53
    },
    {
      "dimensions": [
        {
          "name": "disk",
          "origin_value": "vda",
          "value": "2e84018fc8b4484b94e89aae212fe615"
        },
        {
          "name": "instance_id",
          "value": "8f3058e2-64aa-42d7-ba68-9df1cee811db"
        }
      ],
      "timestamp": 1731574206166,
      "unit": "Byte/s",
      "value": 17885.87
    }
  ],
  "metric_dimension": "instance_id,disk",
  "metric_name": "disk_agt_write_bytes_rate",
  "namespace": "AGT.ECS"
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
