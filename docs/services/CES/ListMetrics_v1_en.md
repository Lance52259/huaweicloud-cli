# ListMetrics

This API is used to list metrics. You can specify the namespace, metric name, dimension, sorting order, start records, and the maximum number of records.

Notes:
After a cloud service resource is deleted, its data is cached for 3 hours, so metrics of the resource can still be queried within the 3 hours.

- Service: CES (CES)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/metrics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dim.0
    optional    string    query    **Definition**
    First dimension of a metric. A maximum of four dimensions are supported. The dimension format is dim.{i}=key,value. A **key,value** example is **instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d**.
    For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    Format: dim.0=key,value. **key** and **value** are separated by a comma (,).
    **key** must start with a letter. It can contain letters, digits, underscores (_), and hyphens (-) and allows 1 to 32 characters.
    **value** can contain letters, digits, underscores (_), hyphens (-), periods (.), slashes (/), number signs (#), and parentheses. It cannot start with a hyphen (-) but can start with an asterisk (*) or other allowed characters. It allows 1 to 256 characters.
    **Default Value**
    N/A
  --dim.1
    optional    string    query    **Definition**
    Second dimension of a metric. A maximum of four dimensions are supported. The dimension format is dim.{i}=key,value. A **key,value** example is **instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d**.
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
    Third dimension of a metric. A maximum of four dimensions are supported. The dimension format is dim.{i}=key,value. A **key,value** example is **instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d**.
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
    Fourth dimension of a metric. A maximum of four dimensions are supported. The dimension format is dim.{i}=key,value. A **key,value** example is **instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d**.
    For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    Format: dim.3=key,value. **key** and **value** are separated by a comma (,).
    **key** must start with a letter. It can contain letters, digits, underscores (_), and hyphens (-) and allows 1 to 32 characters.
    **value** can contain letters, digits, underscores (_), hyphens (-), periods (.), slashes (/), number signs (#), and parentheses. It cannot start with a hyphen (-) but can start with an asterisk (*) or other allowed characters. It allows 1 to 256 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum number of records that can be queried at a time.
    **Constraints**
    N/A
    **Range**
    [1,1000]
    **Default Value**
    1000
  --metric_name
    optional    string    query    **Definition**
    Metric name of the resource, for example, **cpu_util** of the ECS monitoring metric.
    For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value must start with a letter. It can contain letters, digits, underscores (_), and hyphens (-) and allows 1 to 96 characters.
    **Default Value**
    N/A
  --namespace
    optional    string    query    **Definition**
    Service namespace, for example, the namespace of ECS is **SYS.ECS**.
    For details about service namespaces, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the format of service.item, where **service** and **item** are separated by a period (.).
    **service** and **item** each must start with a letter. They can contain letters, digits, and underscores (_) and allow 3 to 32 characters.
    **Default Value**
    N/A
  --order
    optional    string    query    **Definition**
    Sorting order of query results.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **asc**: ascending.
    - **desc**: descending.
    **Default Value**
    asc
  --start
    optional    string    query    **Definition**
    Start value of pagination. The format is namespace.metric_name.key:value.
    Example: **start=SYS.ECS.cpu_util.instance_id:d9112af5-6913-4f3b-bd0a-3f96711e004d**
    **Constraints**
    N/A
    **Range**
    The first request is sent with an empty string. Subsequent requests are sent with the value of **marker** in the return value of the previous page as the pagination start value of the next page.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListMetrics/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListMetrics/v1 --skeleton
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
    "limit": 1,
    "metric_name": "value",
    "namespace": "value",
    "order": "value",
    "start": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListMetrics/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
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
  metrics.[N].metric_name
    string    **Definition**
    Metric name.
    **Range**
    N/A
  metrics.[N].namespace
    string    **Definition**
    Service namespace.
    **Range**
    N/A
  metrics.[N].unit
    string    **Definition**
    Metric unit.
    **Range**
    N/A
  meta_data.count
    integer    **Definition**
    Number of records that can be returned.
    **Range**
    N/A
  meta_data.total
    integer    **Definition**
    Total number of records.
    **Range**
    N/A
  meta_data.marker
    string    **Definition**
    Start of the next page, which is used for pagination.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "meta_data": {
    "count": 1,
    "marker": "SYS.ECS.cpu_util.instance_id:d9112af5-6913-4f3b-bd0a-3f96711e004d",
    "total": 7
  },
  "metrics": [
    {
      "dimensions": [
        {
          "name": "instance_id",
          "value": "d9112af5-6913-4f3b-bd0a-3f96711e004d"
        }
      ],
      "metric_name": "cpu_util",
      "namespace": "SYS.ECS",
      "unit": "%"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
