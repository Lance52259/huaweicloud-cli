# ShowWidget

This API is used to query information about a graph.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/widgets/{{widget_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --widget_id
    required    string    path    **Definition**
    Graph ID.
    **Constraints**
    N/A
    **Range**
    The value must start with **wg** and is followed by 22 characters of letters, digits, or a combination of both. The total length is 24 characters.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CES ShowWidget/v2 --cli-profile=profileName --project_id=value --widget_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  widget_id
    string    **Definition**
    Graph ID.
    **Range**
    The value must start with **wg** and is followed by 22 characters of letters, digits, or a combination of both. The total length is 24 characters.
  group_id
    string    **Definition**
    Graph group ID.
    **Range**
    The value must start with **dg** and is followed by 22 characters of letters, digits, or a combination of both. The total length is 24 characters. The value can also be **default** (no grouping).
  metrics.[N].namespace
    string    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
  metrics.[N].dimensions.name
    string    **Definition**
    Dimension name.
    **Range**
    Multiple dimensions are separated by commas (,). For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg). The value must start with a letter. Each dimension allows 1 to 32 characters and can only contain letters, digits, underscores (_), and hyphens (-). Multiple dimensions are separated by commas (,). The value can contain 1 to 131 characters. A maximum of four dimensions are supported. Example: **instance_id** for single-dimension scenarios and **instance_id,disk** for multi-dimension scenarios.
  metrics.[N].dimensions.filter_type
    string    **Definition**
    Resource type.
    **Range**
    - **all_instances**: all resources.
    - **specific_instances**: specified resources.
    - **resource_groups**: resource groups.
  metrics.[N].dimensions.values.[N]
    array<string>    **Definition**
    Dimension value.
    **Range**
    The length is 1 to 1,024 characters. Multiple dimension values are separated by commas (,) and correspond to dimension names in sequence.
  metrics.[N].metric_name
    string    **Definition**
    Multiple metric names.
    **Range**
    The value can contain 1 to 1,080 characters. Multiple metric names are separated by commas (,).
  metrics.[N].y_axis_position
    string    **Definition**
    Y axis the threshold line aligns with.
    **Range**
    The value can be:
    - **left**: left Y axis.
    - **right**: right Y axis.
  metrics.[N].alias.[N]
    array<string>    **Definition**
    Metric alias.
    **Range**
    [1,128]
  metrics.[N].extra_info.origin_metric_name
    string    **Definition**
    Metric name.
    **Range**
    1 to 4,096 characters
  metrics.[N].extra_info.metric_prefix
    string    **Definition**
    Metric name prefix.
    **Range**
    1 to 4,096 characters
  metrics.[N].extra_info.metric_type
    string    **Definition**
    Metric type.
    **Range**
    1 to 32 characters
  metrics.[N].extra_info.custom_proc_name
    string    **Definition**
    Custom process name.
    **Range**
    1 to 250 characters
  metrics.[N].rollup_enable
    boolean    **Definition**
    Whether to enable aggregation.
    **Range**
    - **true**: enabled
    - **false**: disabled
  metrics.[N].rollup_filter
    string    **Definition**
    Aggregation rule.
    **Range**
    - **last**: latest value
    - **max**: maximum value
    - **min**: minimum value
    - **average**
    - **sum**
  metrics.[N].rollup_dimension
    string    **Definition**
    Aggregation dimension.
    **Range**
    1 to 32 characters
  metrics.[N].last_week_compare_enable
    boolean    **Definition**
    Whether to display comparison data (same period last week).
    **Range**
    - **true**: display
    - **false**: not display
  metrics.[N].yesterday_compare_enable
    boolean    **Definition**
    Whether to display comparison data (same period yesterday).
    **Range**
    - **true**: display
    - **false**: not display
  metrics.[N].metric_dimension
    string    **Definition**
    Metric names, separated by commas (,). For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value must start with a letter. Each dimension allows 1 to 32 characters and can only contain letters, digits, underscores (_), and hyphens (-). Multiple dimensions are separated by commas (,). The value can contain 1 to 131 characters. A maximum of four dimensions are supported. Example: **instance_id** for single-dimension scenarios and **instance_id,disk** for multi-dimension scenarios.
  metrics.[N].top_num
    integer    **Definition**
    Number of displayed data records.
    **Range**
    1 to 200
  metrics.[N].unit
    string    **Definition**
    Unit.
    **Range**
    [0,32]
  metrics.[N].order
    string    **Definition**
    Sorting field.
    **Range**
    - **asc**: ascending
    - **desc**: descending
  metrics.[N].topn_metric_name
    string    **Definition**
    Metric name of a resource. The name must start with a letter and contain only letters, digits, and underscores (_). The length ranges from 1 to 64 characters. For example, **cpu_util** of an ECS indicates the CPU usage of the ECS. **mongo001_command_ps** in DDS indicates the command execution frequency. For details about the metric names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    1 to 96 characters.
  title
    string    **Definition**
    Graph name.
    **Range**
    The value allows 1 to 128 characters, and can contain digits, letters, and the following special characters: "≤<>&%_:/;'?+,~()º[.-
  threshold
    number    **Definition**
    Threshold of metrics on the graph.
    **Range**
    **0** to **1.7976931348623157e+308**
  threshold_enabled
    boolean    **Definition**
    Whether to display the threshold.
    **Range**
    - **true**: display
    - **false**: not display
  view
    string    **Definition**
    Graph type.
    **Range**
    - **bar**: horizontal bar chart.
    - **line**: line chart.
    - **bar_chart**: bar chart.
    - **table**: table.
    - **circular_bar**: radial bar chart.
    - **area_chart**: area chart.
    - **gauge**: gauge chart.
    - **stat**: number.
  metric_display_mode
    string    **Definition**
    Metric display type.
    **Range**
    - **single**: single-metric
    - **multiple**: multi-metric
  properties.filter
    string    **Definition**
    Aggregation type.
    **Range**
    The value can only be **TopN**. This parameter is not available for line charts.
  properties.topN
    integer    **Definition**
    Top N values. In a line chart, this parameter indicates the number of time series data records that are randomly displayed.
    **Range**
    **1** to **2147483647**
  properties.order
    string    **Definition**
    Sorting field.
    **Range**
    - **asc**: ascending
    - **desc**: descending
  properties.description
    string    **Definition**
    Description of the graph.
    **Range**
    [0,200]
  properties.last_week_compare_enable
    boolean    **Definition**
    Whether to display comparison data (same period last week).
    **Range**
    - **true**: display
    - **false**: not display
  properties.yesterday_compare_enable
    boolean    **Definition**
    Whether to display comparison data (same period yesterday).
    **Range**
    - **true**: display
    - **false**: not display
  properties.legend_location
    string    **Definition**
    Legend location.
    **Range**
    - **hide**: Hide the legend.
    - **right**: Place the legend on the right of the graph.
    - **bottom**: Place the legend at the bottom of the graph.
  properties.legend_values.[N]
    array<string>    **Definition**
    Statistical value.
    **Range**
    - **last**: current value
    - **max**: maximum value
    - **min**: minimum value
    - **avg**: average
    - **sum**
  properties.thresholds.[N].threshold
    number    **Definition**
    Threshold of the threshold line configured for the graph.
    **Range**
    **0** to **2147483647**
  properties.thresholds.[N].threshold_color
    string    **Definition**
    Color of the threshold line for the graph.
    **Range**
    - "#B50E65": purple
    - "#F23030": red
    - "#FF8800": orange
    - "#F2E70C": yellow
  properties.is_all_compare_enable
    boolean    **Definition**
    Whether to enable PoP comparison.
    **Range**
    - **true**: enable
    - **false**: disable
  location.top
    integer    **Definition**
    Grids between the graph and the top of the dashboard.
    **Range**
    The value ranges from **0** to **2147483647**.
  location.left
    integer    **Definition**
    Grids between the graph and the left side of the dashboard.
    **Range**
    **0** to **9**
  location.width
    integer    **Definition**
    Graph width.
    **Range**
    **3** to **12**
  location.height
    integer    **Definition**
    Graph height.
    **Range**
    **3** to **2147483647**
  unit
    string    **Definition**
    Unit.
    **Range**
    [0,32]
  create_time
    integer    **Definition**
    Dashboard creation time.
    **Range**
    **1111111111111** to **9999999999999**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1111111111111,
  "location": {
    "height": 3,
    "left": 0,
    "top": 0,
    "width": 4
  },
  "metric_display_mode": "single",
  "metrics": [
    {
      "alias": [
        "cpuutilalias"
      ],
      "dimensions": {
        "filter_type": "all_instances",
        "name": "instance_id"
      },
      "extra_info": {
        "custom_proc_name": "app.sh",
        "metric_prefix": "cpu",
        "metric_type": "type",
        "origin_metric_name": "cpu_util"
      },
      "metric_name": "cpu_util",
      "namespace": "SYS.ECS"
    }
  ],
  "properties": {
    "description": "Simple example.",
    "filter": "topN",
    "last_week_compare_enable": false,
    "legend_location": "right",
    "legend_values": [
      "max",
      "min"
    ],
    "order": "desc",
    "thresholds": [
      {
        "threshold": 90,
        "threshold_color": "#F23030"
      }
    ],
    "topN": 100,
    "yesterday_compare_enable": false
  },
  "threshold": 0.7,
  "threshold_enabled": true,
  "title": "widget_title",
  "unit": "%",
  "view": "bar",
  "widget_id": "wg1234567890123456789012"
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
