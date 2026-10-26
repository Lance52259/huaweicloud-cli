# ShowMetricData

This API is used to query the monitoring metric data at a specified granularity in a specified period of time.

- Service: CES (CES)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/metric-data`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dim.0
    required    string    query    **Definition**
    First-level dimension of a metric. A maximum of four dimensions are supported. The dimension format is dim.{i}=key,value. A **key,value** example is **instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d**.
    For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    Format: dim.0=key,value. **key** and **value** are separated by a comma (,).
    **key** must start with a letter. It can contain letters, digits, underscores (_), and hyphens (-) and allows 1 to 32 characters.
    **value** can contain letters, digits, underscores (_), hyphens (-), periods (.), slashes (/), number signs (#), and parentheses. It cannot start with a hyphen (-) but can start with an asterisk (*) or other allowed characters. It allows 1 to 256 characters.
    **Default Value**
    N/A
  --filter
    required    string    query    **Definition**
    Aggregation method.
    **Constraints**
    N/A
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
    required    integer    query    **Definition**
    Start time of the query. The value is a UNIX timestamp in milliseconds. You are advised to set **from** to at least one period earlier than the current time. This is because Cloud Eye aggregates raw data generated within an aggregation period to the start time of the period. Therefore, if **from** and **to** are within an aggregation period, the query result will be empty due to the aggregation failure. Take the 5-minute period as an example. If the current time is 10:35, the raw data generated between 10:30 and 10:35 will be aggregated to 10:30. Therefore, in this example, if **period** is 5 minutes, **from** should be 10:30 or earlier. Cloud Eye rounds up the value of **from** based on the selected aggregation granularity. Example: **1607146998177**
    **Constraints**
    N/A
    **Range**
    The millisecond-level timestamp range is [1111111111111,9999999999999].
    **Default Value**
    N/A
  --metric_name
    required    string    query    **Definition**
    Metric name of the resource, for example, **cpu_util** of the ECS monitoring metric.
    For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter. It can contain letters, digits, underscores (_), and hyphens (-) and allows 1 to 96 characters.
    **Default Value**
    N/A
  --namespace
    required    string    query    **Definition**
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
    required    integer    query    **Definition**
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
    required    integer    query    **Definition**
    End time of the query. The value is a UNIX timestamp in milliseconds.
    **Constraints**
    The value of **from** must be earlier than that of **to**.
    **Range**
    The millisecond-level timestamp range is [1111111111111,9999999999999].
    **Default Value**
    N/A
  --dim.1
    optional    string    query    **Definition**
    Second-level dimension of a metric. A maximum of four dimensions are supported. The dimension format is dim.{i}=key,value. A **key,value** example is **instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d**.
    For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    Format: dim.1=key,value. **key** and **value** are separated by a comma (,).
    **key** must start with a letter. It can contain letters, digits, underscores (_), and hyphens (-) and allows 1 to 32 characters.
    **value** can contain letters, digits, underscores (_), hyphens (-), periods (.), slashes (/), number signs (#), and parentheses. It cannot start with a hyphen (-) but can start with an asterisk (*) or other allowed characters. It allows 1 to 256 characters.
    **Default Value**
    N/A
  --dim.2
    optional    string    query    **Definition**
    Third-level dimension of a metric. A maximum of four dimensions are supported. The dimension format is dim.{i}=key,value. A **key,value** example is **instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d**.
    For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    Format: dim.2=key,value. **key** and **value** are separated by a comma (,).
    **key** must start with a letter. It can contain letters, digits, underscores (_), and hyphens (-) and allows 1 to 32 characters.
    **value** can contain letters, digits, underscores (_), hyphens (-), periods (.), slashes (/), number signs (#), and parentheses. It cannot start with a hyphen (-) but can start with an asterisk (*) or other allowed characters. It allows 1 to 256 characters.
    **Default Value**
    N/A
  --dim.3
    optional    string    query    **Definition**
    Fourth-level dimension of a metric. A maximum of four dimensions are supported. The dimension format is dim.{i}=key,value. A **key,value** example is **instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d**.
    For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    Format: dim.3=key,value. **key** and **value** are separated by a comma (,).
    **key** must start with a letter. It can contain letters, digits, underscores (_), and hyphens (-) and allows 1 to 32 characters.
    **value** can contain letters, digits, underscores (_), hyphens (-), periods (.), slashes (/), number signs (#), and parentheses. It cannot start with a hyphen (-) but can start with an asterisk (*) or other allowed characters. It allows 1 to 256 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ShowMetricData/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ShowMetricData/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dim.0": "value",
    "dim.1": "value",
    "dim.2": "value",
    "dim.3": "value",
    "filter": "value",
    "from": 1,
    "metric_name": "value",
    "namespace": "value",
    "period": 1,
    "to": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ShowMetricData/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  datapoints.[N].max
    number    **Definition**
    Maximum value of metric data within an aggregation period.
    **Range**
    N/A
  datapoints.[N].min
    number    **Definition**
    Minimum value of metric data within an aggregation period.
    **Range**
    N/A
  datapoints.[N].average
    number    **Definition**
    Average value of metric data within an aggregation period.
    **Range**
    N/A
  datapoints.[N].sum
    number    **Definition**
    Sum of metric data within an aggregation period.
    **Range**
    N/A
  datapoints.[N].variance
    number    **Definition**
    Variance value of metric data within an aggregation period.
    **Range**
    N/A
  datapoints.[N].timestamp
    integer    **Definition**
    Time when the metric was collected. It is a UNIX timestamp in millisecond.
    **Range**
    N/A
  datapoints.[N].unit
    string    **Definition**
    Metric unit.
    **Range**
    N/A
  metric_name
    string    **Definition**
    Metric name, for example, an ECS metric is **cpu_util**.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datapoints": [
    {
      "average": 0,
      "timestamp": 1442341200000,
      "unit": "Count"
    }
  ],
  "metric_name": "cpu_util"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
