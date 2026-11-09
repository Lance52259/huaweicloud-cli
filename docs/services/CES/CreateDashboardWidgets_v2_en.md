# CreateDashboardWidgets

This API is used to create, copy, or batch create graphs on a dashboard.

- Service: CES (CES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/dashboards/{{dashboard_id}}/widgets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dashboard_id
    required    string    path    **Definition**
    Dashboard ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **db** and is followed by 22 characters of letters, digits, or a combination of both. The total length is 24 characters.
    **Default Value**
    N/A
  --[N].group_id
    optional    string    body    **Definition**
    Graph group ID.
    **Constraints**
    N/A
    **Range**
    The value must start with **dg** and is followed by 22 characters of letters, digits, or a combination of both. The total length is 24 characters.
    **Default Value**
    N/A
  --[N].location.height
    optional    integer    body    **Definition**
    Graph height.
    **Constraints**
    N/A
    **Range**
    The value ranges from **3** to **2147483647**.
    **Default Value**
    N/A
  --[N].location.left
    optional    integer    body    **Definition**
    Grids between the graph and the left side of the dashboard.
    **Constraints**
    N/A
    **Range**
    **0** to **9**
    **Default Value**
    N/A
  --[N].location.top
    optional    integer    body    **Definition**
    Grids between the graph and the top of the dashboard.
    **Constraints**
    N/A
    **Range**
    The value ranges from **0** to **2147483647**.
    **Default Value**
    N/A
  --[N].location.width
    optional    integer    body    **Definition**
    Graph width.
    **Constraints**
    N/A
    **Range**
    **3** to **12**
    **Default Value**
    N/A
  --[N].metric_display_mode
    optional    string    body    **Definition**
    Metric display type.
    **Constraints**
    N/A
    **Range**
    - **single**: single-metric
    - **multiple**: multi-metric
    **Default Value**
    N/A
  --[N].metrics.[N].alias.[N]
    optional    array<string>    body    **Definition**
    Metric alias.
    **Constraints**
    N/A
    **Range**
    [1,128]
    **Default Value**
    N/A
  --[N].metrics.[N].dimensions.filter_type
    optional    string    body    **Definition**
    Resource type.
    **Constraints**
    1. When you set **view** to **bar_chart**, **bar**, **circular_bar**, or **table**, **filter_type** cannot be set to **specific_instances**.
    2. When **rollup_enable** is left blank, **filter_type** cannot be set to **resource_groups**.
    **Range**
    - **all_instances**: all resources.
    - **specific_instances**: specified resources.
    - **resource_groups**: resource groups.
    **Default Value**
    N/A
  --[N].metrics.[N].dimensions.name
    optional    string    body    **Definition**
    Dimension name.
    **Constraints**
    N/A
    **Range**
    Multiple dimensions are separated by commas (,). For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg). The value must start with a letter. Each dimension allows 1 to 32 characters and can only contain letters, digits, underscores (_), and hyphens (-). Multiple dimensions are separated by commas (,). The value can contain 1 to 131 characters. A maximum of four dimensions are supported. Example: **instance_id** for single-dimension scenarios and **instance_id,disk** for multi-dimension scenarios.
    **Default Value**
    N/A
  --[N].metrics.[N].dimensions.values.[N]
    optional    array<string>    body    **Definition**
    Dimension value.
    **Constraints**
    N/A
    **Range**
    Multiple dimension values are separated by commas (,) and correspond to dimension names in sequence. The length is 1 to 1,024 characters.
    **Default Value**
    N/A
  --[N].metrics.[N].extra_info.custom_proc_name
    optional    string    body    **Definition**
    Custom process name.
    **Constraints**
    N/A
    **Range**
    1 to 250 characters
    **Default Value**
    N/A
  --[N].metrics.[N].extra_info.metric_prefix
    optional    string    body    **Definition**
    Metric name prefix.
    **Constraints**
    N/A
    **Range**
    1 to 4,096 characters
    **Default Value**
    N/A
  --[N].metrics.[N].extra_info.metric_type
    optional    string    body    **Definition**
    Metric type.
    **Constraints**
    N/A
    **Range**
    1 to 32 characters
    **Default Value**
    N/A
  --[N].metrics.[N].extra_info.origin_metric_name
    optional    string    body    **Definition**
    Metric name.
    **Constraints**
    N/A
    **Range**
    1 to 4,096 characters
    **Default Value**
    N/A
  --[N].metrics.[N].last_week_compare_enable
    optional    boolean    body    **Definition**
    Whether to display comparison data (same period last week).
    **Constraints**
    N/A
    **Range**
    - **true**: display
    - **false**: not display
    **Default Value**
    N/A
  --[N].metrics.[N].metric_dimension
    optional    string    body    **Definition**
    Metric names, separated by commas (,). For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg). Each dimension name must start with a letter. It allows 1 to 32 characters and can contain only letters, digits, underscores (_), and hyphens (-). Multiple dimensions are separated by commas (,). The value can contain 1 to 131 characters. A maximum of four dimensions are supported. Example: **instance_id** for single-dimension scenarios and **instance_id,disk** for multi-dimension scenarios.
    **Constraints**
    N/A
    **Range**
    1 to 131 characters.
    **Default Value**
    N/A
  --[N].metrics.[N].metric_name
    optional    string    body    **Definition**
    Multiple metric names.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 1,080 characters. Multiple metric names are separated by commas (,).
    **Default Value**
    N/A
  --[N].metrics.[N].namespace
    optional    string    body    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
    **Default Value**
    N/A
  --[N].metrics.[N].order
    optional    string    body    **Definition**
    Sorting field.
    **Constraints**
    N/A
    **Range**
    - **asc**: ascending
    - **desc**: descending
    **Default Value**
    N/A
  --[N].metrics.[N].rollup_dimension
    optional    string    body    **Definition**
    Aggregation dimension.
    **Constraints**
    N/A
    **Range**
    1 to 32 characters
    **Default Value**
    N/A
  --[N].metrics.[N].rollup_enable
    optional    boolean    body    **Definition**
    Whether to enable aggregation.
    **Constraints**
    If **rollup_enable** is enabled, **rollup_filter** and **rollup_dimension** are mandatory.
    **Range**
    - **true**: enabled
    - **false**: disabled
    **Default Value**
    false
  --[N].metrics.[N].rollup_filter
    optional    string    body    **Definition**
    Aggregation rule.
    **Constraints**
    If **rollup_enable** is enabled, **rollup_filter** and **rollup_dimension** are mandatory.
    **Range**
    - **last**: latest value
    - **max**: maximum value
    - **min**: minimum value
    - **average**
    - **sum**
    **Default Value**
    N/A
  --[N].metrics.[N].top_num
    optional    integer    body    **Definition**
    Number of displayed data records.
    **Constraints**
    N/A
    **Range**
    1 to 200
    **Default Value**
    N/A
  --[N].metrics.[N].topn_metric_name
    optional    string    body    **Definition**
    Metric name of a resource. The name must start with a letter and contain only letters, digits, and underscores (_). The length ranges from 1 to 64 characters. For example, **cpu_util** of an ECS indicates the CPU usage of the ECS. **mongo001_command_ps** in DDS indicates the command execution frequency. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    1 to 96 characters.
    **Default Value**
    N/A
  --[N].metrics.[N].unit
    optional    string    body    **Definition**
    Unit.
    **Constraints**
    N/A
    **Range**
    [0,32]
    **Default Value**
    N/A
  --[N].metrics.[N].y_axis_position
    optional    string    body    **Definition**
    Y axis the threshold line aligns with.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **left**: left Y axis.
    - **right**: right Y axis.
    **Default Value**
    N/A
  --[N].metrics.[N].yesterday_compare_enable
    optional    boolean    body    **Definition**
    Whether to display comparison data (same period yesterday).
    **Constraints**
    N/A
    **Range**
    - **true**: display
    - **false**: not display
    **Default Value**
    N/A
  --[N].properties.description
    optional    string    body    **Definition**
    Description of the graph.
    **Constraints**
    N/A
    **Range**
    0 to 200
    **Default Value**
    N/A
  --[N].properties.filter
    optional    string    body    **Definition**
    Aggregation type.
    **Constraints**
    This parameter is not available for line charts.
    **Range**
    The value can only be **TopN**.
    **Default Value**
    N/A
  --[N].properties.is_all_compare_enable
    optional    boolean    body    **Definition**
    Whether to enable PoP comparison.
    **Constraints**
    N/A
    **Range**
    - **true**: enable
    - **false**: disable
    **Default Value**
    N/A
  --[N].properties.last_week_compare_enable
    optional    boolean    body    **Definition**
    Whether to display comparison data (same period last week).
    **Constraints**
    N/A
    **Range**
    - **true**: display
    - **false**: not display
    **Default Value**
    N/A
  --[N].properties.legend_location
    optional    string    body    **Definition**
    Legend location.
    **Constraints**
    This parameter is not available for tables.
    **Range**
    - **hide**: Hide the legend.
    - **right**: Place the legend on the right of the graph.
    - **bottom**: Place the legend at the bottom of the graph.
    **Default Value**
    N/A
  --[N].properties.legend_values.[N]
    optional    array<string>    body    **Definition**
    Statistical value.
    **Constraints**
    N/A
    **Range**
    - **last**: current value
    - **max**: maximum value
    - **min**: minimum value
    - **avg**: average
    - **sum**
    **Default Value**
    N/A
  --[N].properties.order
    optional    string    body    **Definition**
    Sorting field.
    **Constraints**
    This parameter is not available for line charts.
    **Range**
    - **asc**: ascending
    - **desc**: descending
    **Default Value**
    N/A
  --[N].properties.thresholds.[N].threshold
    optional    number    body    **Definition**
    Threshold of the threshold line configured for the graph.
    **Constraints**
    N/A
    **Range**
    The value ranges from **0** to **2147483647**.
    **Default Value**
    N/A
  --[N].properties.thresholds.[N].threshold_color
    optional    string    body    **Definition**
    Color of the threshold line for the graph.
    **Constraints**
    N/A
    **Range**
    - "#B50E65": purple
    - "#F23030": red
    - "#FF8800": orange
    - "#F2E70C": yellow
    **Default Value**
    N/A
  --[N].properties.topN
    optional    integer    body    **Definition**
    Top N values. In a line chart, this parameter indicates the number of time series data records that are randomly displayed.
    **Constraints**
    N/A
    **Range**
    **1** to **2147483647**
    **Default Value**
    100
  --[N].properties.yesterday_compare_enable
    optional    boolean    body    **Definition**
    Whether to display comparison data (same period yesterday).
    **Constraints**
    N/A
    **Range**
    - **true**: display
    - **false**: not display
    **Default Value**
    N/A
  --[N].threshold
    optional    number    body    **Definition**
    Threshold of metrics on the graph.
    **Constraints**
    N/A
    **Range**
    **0** to **1.7976931348623157e+308**
    **Default Value**
    N/A
  --[N].threshold_enabled
    optional    boolean    body    **Definition**
    Whether to display the threshold.
    **Constraints**
    N/A
    **Range**
    - **true**: display
    - **false**: not display
    **Default Value**
    N/A
  --[N].title
    optional    string    body    **Definition**
    Graph name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters, and can contain digits, letters, and the following special characters: "≤<>&%_:/;'?+,~()º[.-
    **Default Value**
    N/A
  --[N].unit
    optional    string    body    **Definition**
    Unit.
    **Constraints**
    N/A
    **Range**
    [0,32]
    **Default Value**
    N/A
  --[N].view
    optional    string    body    **Definition**
    Graph type.
    **Constraints**
    N/A
    **Range**
    - **bar**: horizontal bar chart.
    - **line**: line chart.
    - **bar_chart**: bar chart.
    - **table**: table.
    - **circular_bar**: radial bar chart.
    - **area_chart**: area chart.
    - **gauge**: gauge chart.
    - **stat**: number.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES CreateDashboardWidgets/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES CreateDashboardWidgets/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group_id": "grxxx",
    "location": {
      "height": "3",
      "left": "1",
      "top": "0",
      "width": "3"
    },
    "metric_display_mode": "single",
    "metrics": [
      {
        "alias": [
          {}
        ],
        "dimensions": {
          "filter_type": "all_instances",
          "name": "cluster,instance",
          "values": [
            {}
          ]
        },
        "extra_info": {
          "custom_proc_name": "xxxx",
          "metric_prefix": "xxxx",
          "metric_type": "xxxx",
          "origin_metric_name": "xxxx"
        },
        "last_week_compare_enable": true,
        "metric_dimension": "cluster,instance",
        "metric_name": "cpu_util,disk_util",
        "namespace": "SYS.XXX",
        "order": "asc",
        "rollup_dimension": "instance_id",
        "rollup_enable": true,
        "rollup_filter": "sum",
        "top_num": "10",
        "topn_metric_name": "cpu_util",
        "unit": "byte/s",
        "y_axis_position": "left",
        "yesterday_compare_enable": true
      }
    ],
    "properties": {
      "description": "Simple graph description.",
      "filter": "topN",
      "is_all_compare_enable": true,
      "last_week_compare_enable": true,
      "legend_location": "hide",
      "legend_values": [
        {}
      ],
      "order": "asc",
      "thresholds": [
        {
          "threshold": 90,
          "threshold_color": "#F23030"
        }
      ],
      "topN": "10",
      "yesterday_compare_enable": true
    },
    "threshold": 90,
    "threshold_enabled": true,
    "title": "xxx-cpu",
    "unit": "byte/s",
    "view": "bar"
  },
  "path": {
    "dashboard_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES CreateDashboardWidgets/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  widget_ids.[N]
    array<string>    **Definition**
    Dashboard ID.
    **Range**
    The value must start with **wg** and is followed by 22 characters of letters, digits, or a combination of both. The total length is 24 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "widget_ids": [
    "wgx234567890123456789012"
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
### Error response example (HTTP 401)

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
