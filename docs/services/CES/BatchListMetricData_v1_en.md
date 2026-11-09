# BatchListMetricData

This API is used to query the monitoring data of specified metrics within a specified time range and a specified granularity in batches. You can query the monitoring data of up to 500 metrics in batches. The default maximum query intervals (the **to-from** value) for different periods and numbers of metrics to be queried are different. The following requirements must be met: Number of metrics x (**to-from** value)/Monitoring period ≤ 3000. If the obtained value is greater than 3000, the **from** value is automatically adjusted to meet the requirements.

- Service: CES (CES)
- API Version: v1
- Request: `POST /V1.0/{{project_id}}/batch-query-metric-data`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --filter
    required    string    body    **Definition**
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
  --from
    required    integer    body    **Definition**
    Start time of the query. The value is a UNIX timestamp in milliseconds.
    **Constraints**
    When **period** is set to **1**, if (**to** – **from**) > 4 x 3,600 x 1,000, adjust the value of **from** to **to** – 4 x 3,600 x 1,000.
    When period is set to **300**, if (**to** – **from**) > 24 x 3,600 x 1,000, adjust **from** to **to** – 24 x 3,600 x 1,000.
    When **period** is set to 1200, if (**to** – **from**) is greater than 3 x 24 x 3,600 x 1,000, adjust **from** to **to** – 3 x 24 x 3,600 x 1,000.
    When period is set to **3600**, if (**to** – **from**) > 10 x 24 x 3,600 x 1,000, adjust **from** to **to** – 10 x 24 x 3,600 x 1,000.
    When **period** is set to **14400**, if (**to** – **from**) > 30 x 24 x 3,600 x 1,000, adjust **from** to **to** – 30 x 24 x 3,600 x 1,000.
    When **period** is set to **86400**, if (**to** – **from**) > 180 x 24 x 3,600 x 1,000, adjust **from** to **to** – 180 x 24 x 3,600 x 1,000.
    **Range**
    The millisecond-level timestamp range is [1111111111111,9999999999999].
    **Default Value**
    N/A
  --metrics.[N].dimensions.[N].name
    required    string    body    **Definition**
    Dimension of a resource. For example, the dimension of an ECS is **instance_id**. A maximum of four dimensions are supported. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value starts with a letter and allows 1 to 32 characters. It can contain only letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --metrics.[N].dimensions.[N].value
    required    string    body    **Definition**
    Resource dimension value, which is an instance ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
    **Constraints**
    N/A
    **Range**
    1 to 256 characters
    **Default Value**
    N/A
  --metrics.[N].metric_name
    required    string    body    **Definition**
    Metric ID. For example, if the metric of an ECS is CPU usage, **metric_name** is **cpu_util**. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). For example, the ECS metric **cpu_util** indicates the CPU usage of an ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency. It allows 1 to 96 characters.
    **Default Value**
    N/A
  --metrics.[N].namespace
    required    string    body    **Definition**
    Service namespace, for example, the namespace of ECS is **SYS.ECS**.
    For details about service namespaces, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the format of service.item, where **service** and **item** are separated by a period (.).
    **service** and **item** each must start with a letter. They can contain letters, digits, and underscores (_) and allow 3 to 32 characters.
    **Default Value**
    N/A
  --period
    required    string    body    **Definition**
    Aggregation granularity of monitoring data. For details about the aggregation, see [What Is Aggregation?](https://support.huaweicloud.com/en-us/ces_faq/ces_faq_0009.html)
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **1**: real-time data of monitored resources.
    - **60**: Data is aggregated every one minute (one data point per minute).
    - **300**: Data is aggregated every 5 minutes (one data point every 5 minutes).
    - **1200**: Data is aggregated every 20 minutes (one data point every 20 minutes).
    - **3600**: Data is aggregated every hour (one data point per hour).
    - **14400**: Data is aggregated every 4 hours (one data point every four hours).
    - **86400**: Data is aggregated every one day (one data point per day).
    **Default Value**
    N/A
  --to
    required    integer    body    **Definition**
    End time of the query. The value is a UNIX timestamp in milliseconds.
    **Constraints**
    The value of **from** must be earlier than that of **to**.
    **Range**
    The millisecond-level timestamp range is [1111111111111,9999999999999].
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES BatchListMetricData/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES BatchListMetricData/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "filter": "average",
    "from": 1234567898765,
    "metrics": [
      {
        "dimensions": [
          {
            "name": "string",
            "value": "string"
          }
        ],
        "metric_name": "cpu_util",
        "namespace": "SYS.ECS"
      }
    ],
    "period": "1",
    "to": 1234567898765
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES BatchListMetricData/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metrics.[N].unit
    string    **Definition**
    Metric unit.
    **Range**
    N/A
  metrics.[N].datapoints.[N].max
    number    **Definition**
    Maximum value of metric data within an aggregation period.
    **Range**
    N/A
  metrics.[N].datapoints.[N].min
    number    **Definition**
    Minimum value of metric data within an aggregation period.
    **Range**
    N/A
  metrics.[N].datapoints.[N].average
    number    **Definition**
    Average value of metric data within an aggregation period.
    **Range**
    N/A
  metrics.[N].datapoints.[N].sum
    number    **Definition**
    Sum of metric data within an aggregation period.
    **Range**
    N/A
  metrics.[N].datapoints.[N].variance
    number    **Definition**
    Variance value of metric data within an aggregation period.
    **Range**
    N/A
  metrics.[N].datapoints.[N].timestamp
    integer    **Definition**
    Time when the metric was collected. It is a UNIX timestamp in millisecond.
    **Range**
    N/A
  metrics.[N].namespace
    string    **Definition**
    Service namespace.
    **Range**
    N/A
  metrics.[N].metric_name
    string    **Definition**
    Metric name, for example, an ECS metric is **cpu_util**.
    **Range**
    N/A
  metrics.[N].dimensions.[N].name
    string    **Definition**
    Dimension of a resource. For example, the dimension of an ECS is **instance_id**. A maximum of four dimensions are supported. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value starts with a letter and allows 1 to 32 characters. It can contain only letters, digits, underscores (_), and hyphens (-).
  metrics.[N].dimensions.[N].value
    string    **Definition**
    Resource dimension value, which is an instance ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
    **Range**
    1 to 256 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metrics": [
    {
      "datapoints": [
        {
          "average": 0,
          "timestamp": 1484401920000
        },
        {
          "average": 1,
          "timestamp": 1484407920000
        }
      ],
      "dimensions": [
        {
          "name": "instance_id",
          "value": "33328f02-3814-422e-b688-bfdba93d4050"
        }
      ],
      "metric_name": "cpu_util",
      "namespace": "MINE.APP",
      "unit": "request/s"
    },
    {
      "datapoints": [
        {
          "average": 2.3,
          "timestamp": 1484401920000
        },
        {
          "average": 1.2,
          "timestamp": 1484407920000
        }
      ],
      "dimensions": [
        {
          "name": "instance_id",
          "value": "33328f02-3814-422e-b688-bfdba93d4051"
        }
      ],
      "metric_name": "cpu_util",
      "namespace": "MINE.APP",
      "unit": "request/s"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
