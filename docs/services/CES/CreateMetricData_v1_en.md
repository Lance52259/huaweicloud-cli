# CreateMetricData

This API is used to add one or more pieces of metric monitoring data. **Constraints**
1. The size of a POST request cannot exceed 512 KB. Otherwise, the request will be denied.
2. The period for sending POST requests must be shorter than the minimum aggregation period. Otherwise, the aggregated data will be noncontinuous. For example, if the aggregation period is 5 minutes and the POST request sending period is 7 minutes, the data will be aggregated every 10 minutes, rather than 5 minutes.
3. The **collect_time** value in the POST request body must fall between three days before and 10 minutes after the current time. Otherwise, metric data cannot be added.
4. Cloud Eye discards metric data if the gap between **collect_time** and the metric reporting time (time when the metric reporting API is called) exceeds 10 minutes during aggregation. You can view only the raw metric data of the last two days. The delayed metric data will not be displayed in the aggregated data. For example, if the Cloud Eye API is called at 14:20:00 to report data and the value of **collect_time** in the request body is 14:05:00, the reporting is delayed by 15 minutes.

- Service: CES (CES)
- API Version: v1
- Request: `POST /V1.0/{{project_id}}/metric-data`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --[N].collect_time
    optional    integer    body    **Definition**:
    Time when the data was collected. The value is a UNIX timestamp in milliseconds.
    **Constraints**:
    N/A
    **Range**:
    Since there is a latency between the client and the server, the timestamp when data was inserted must be within the time range [Current time – 3d + 10s, Current time + 10 mins – 10s]. In this way, the data will be inserted to the database without being affected by the latency.
    **Default Value**:
    N/A
  --[N].metric.dimensions.[N].name
    optional    string    body    **Definition**
    Dimension of a resource. For example, the dimension of an ECS is **instance_id**. A maximum of four dimensions are supported. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value starts with a letter and allows 1 to 32 characters. It can contain only letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --[N].metric.dimensions.[N].value
    optional    string    body    **Definition**
    Resource dimension value, which is an instance ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
    **Constraints**
    N/A
    **Range**
    1 to 256 characters
    **Default Value**
    N/A
  --[N].metric.metric_name
    optional    string    body    **Definition**
    Metric ID. For example, if the metric of an ECS is CPU usage, **metric_name** is **cpu_util**. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency. It allows 1 to 96 characters.
    **Default Value**
    N/A
  --[N].metric.namespace
    optional    string    body    **Definition**
    Service namespace, for example, the namespace of ECS is **SYS.ECS**.
    For details about service namespaces, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the format of service.item, where **service** and **item** are separated by a period (.).
    **service** and **item** each must start with a letter. They can contain letters, digits, and underscores (_) and allow 3 to 32 characters.
    **Default Value**
    N/A
  --[N].ttl
    optional    integer    body    **Definition**:
    Data validity period, in seconds. If the validity period expires, data will be automatically deleted.
    **Constraints**:
    N/A
    **Range**:
    The value is an integer ranging from **1** to **604800**.
    **Default Value**:
    N/A
  --[N].type
    optional    string    body    **Definition**:
    Data type.
    **Constraints**:
    N/A
    **Range**:
    The value can be:
    - **int**: integer
    - **float**: floating point number
    **Default Value**:
    N/A
  --[N].unit
    optional    string    body    **Definition**:
    Data unit.
    **Constraints**:
    N/A
    **Range**:
    [0,32]
    **Default Value**:
    N/A
  --[N].value
    optional    number    body    **Definition**:
    Value of the monitored metric data to be added.
    **Constraints**:
    N/A
    **Range**:
    The value can be an integer or a floating point number.
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud CES CreateMetricData/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES CreateMetricData/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "collect_time": 1,
    "metric": {
      "dimensions": [
        {
          "name": "value",
          "value": "value"
        }
      ],
      "metric_name": "value",
      "namespace": "value"
    },
    "ttl": 1,
    "type": "value",
    "unit": "value",
    "value": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CES CreateMetricData/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
