# ShowWidget

查询指定监控视图信息

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/widgets/{{widget_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --widget_id
    required    string    path    **参数解释**:
    监控视图id。
    **约束限制**:
    不涉及。
    **取值范围**:
    字符串必须以wg开头，包含22个字母和数字，长度为24个字符。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud CES ShowWidget/v2 --cli-profile=profileName --project_id=value --widget_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  widget_id
    string    **参数解释**
    视图id
    **取值范围**
    字符串必须以wg开头，后跟22个字母和数字，总长度为24个字符
  group_id
    string    **参数解释**
    视图分组id
    **取值范围**
    字符串必须以dg开头，包含22个字母和数字，长度为24个字符或者为default，default代表不分组
  metrics.[N].namespace
    string    **参数解释**
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)
    **取值范围**
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
  metrics.[N].dimensions.name
    string    **参数解释**：
    维度名称。
    **取值范围**：
    多维度用逗号分隔，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。必须以字母开头，只能包含0-9/a-z/A-Z/_/-，多维度用","分隔，每个维度的最大长度为32。总长度为[1,131]个字符。目前最大支持4个维度。举例：单维度场景：instance_id；多维度场景：instance_id,disk
  metrics.[N].dimensions.filter_type
    string    **参数解释**：
    资源类型。
    **取值范围**：
    - all_instances: 全部资源
    - specific_instances: 指定资源
    - resource_groups:资源分组
  metrics.[N].dimensions.values.[N]
    array<string>    **参数解释**：
    维度值。
    **取值范围**：
    长度为[1,1024]个字符，多维度用逗号分隔，与维度名顺序一一对应
  metrics.[N].metric_name
    string    **参数解释**
    多个指标名称
    **取值范围**
    长度为[1,1080]个字符，多个指标名称之间用逗号隔开
  metrics.[N].y_axis_position
    string    **参数解释**
    阈值线所在的Y轴位置              
    **取值范围**
    枚举值：
    - left 左Y轴
    - right 右Y轴
  metrics.[N].alias.[N]
    array<string>    **参数解释**
    指标别名
    **取值范围**
    长度为[1,128]个字符
  metrics.[N].extra_info.origin_metric_name
    string    **参数解释**
    指标名称
    **取值范围**
    长度为[1,4096]个字符
  metrics.[N].extra_info.metric_prefix
    string    **参数解释**
    指标名称前缀
    **取值范围**
    长度为[1,4096]个字符
  metrics.[N].extra_info.metric_type
    string    **参数解释**
    指标类型
    **取值范围**
    长度为[1,32]个字符
  metrics.[N].extra_info.custom_proc_name
    string    **参数解释**
    自定义进程名称
    **取值范围**
    长度为[1,250]个字符
  metrics.[N].rollup_enable
    boolean    **参数解释**
    是否开启聚合
    **取值范围**
    - true：表示开启聚合
    - false：表示不开启聚合
  metrics.[N].rollup_filter
    string    **参数解释**
    聚合规则
    **取值范围**
    - last:最新值
    - max:最大值
    - min:最小值
    - average:平均值
    - sum:求和值
  metrics.[N].rollup_dimension
    string    **参数解释**
    聚合维度
    **取值范围**
    长度为[1,32]个字符
  metrics.[N].last_week_compare_enable
    boolean    **参数解释**
    是否展示同比（上周同一时间）数据
    **取值范围**
    - true:展示
    - false:不展示
  metrics.[N].yesterday_compare_enable
    boolean    **参数解释**
    是否展示环比（昨天同一时间）数据
    **取值范围**
    - true:展示
    - false:不展示
  metrics.[N].metric_dimension
    string    **参数解释**
    维度名称，多维度用逗号分隔，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。         
    **取值范围**
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-，多维度用","分隔，每个维度的最大长度为32。总长度为[1,131]个字符。目前最大支持4个维度。举例：单维度场景：instance_id；多维度场景：instance_id,disk
  metrics.[N].top_num
    integer    **参数解释**
    展示数据数量              
    **取值范围**
    最小值为1，最大值为200
  metrics.[N].unit
    string    **参数解释**
    单位
    **取值范围**
    长度为[0,32]个字符
  metrics.[N].order
    string    **参数解释**
    排序字段              
    **取值范围**
    - asc:正序
    - desc:倒序
  metrics.[N].topn_metric_name
    string    **参数解释**
    资源的监控指标名称，必须以字母开头，只能包含0-9/a-z/A-Z/_，字符长度最短为1，最大为64；如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率；各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **取值范围**
    长度为[1,96]个字符
  title
    string    **参数解释**
    监控视图标题
    **取值范围**
    长度为[1,128]个字符，允许包括以下内容：1、中文汉字；2、拉丁字母；3、英文大小写字母；4、数字(0-9)；5、符号： ” " ≤ < > & % _ : / ; “ ' ? + , ~ ， （ ） º ( ) [ . -
  threshold
    number    **参数解释**
    监控视图指标的阈值
    **取值范围**
    最小值为0，最大值为1.7976931348623157e+308
  threshold_enabled
    boolean    **参数解释**
    阈值是否展示
    **取值范围**
    - true:展示
    - false:不展示
  view
    string    **参数解释**
    监控视图图表类型
    **取值范围**
    - bar:条形图
    - line:折线图
    - bar_chart:柱状图
    - table:表格
    - circular_bar:环形柱状图
    - area_chart:面积图
    - gauge:仪表盘
    - stat:数字
  metric_display_mode
    string    **参数解释**
    指标展示类型
    **取值范围**
    - single:单指标展示
    - multiple:多指标展示
  properties.filter
    string    **参数解释**
    聚合类型
    **取值范围**
    目前只有TopN这一种类型，折线图不支持该参数
  properties.topN
    integer    **参数解释**
    Top前N个；折线图时为随机展示的时序数据条数
    **取值范围**
    最小值为1，最大值为2147483647
  properties.order
    string    **参数解释**
    排序字段
    **取值范围**
    - asc:正序
    - desc:倒序
  properties.description
    string    **参数解释**
    监控视图的描述信息
    **取值范围**
    长度为[0,200]个字符
  properties.last_week_compare_enable
    boolean    **参数解释**
    是否展示同比（上周同一时间）数据
    **取值范围**
    - true:展示
    - false:不展示
  properties.yesterday_compare_enable
    boolean    **参数解释**
    是否展示环比（昨天同一时间）数据
    **取值范围**
    - true:展示
    - false:不展示
  properties.legend_location
    string    **参数解释**
    图例位置标记
    **取值范围**
    - hide:表示隐藏图例
    - right:表示图例放在监控视图右侧
    - bottom:表示图例放在监控视图底部
  properties.legend_values.[N]
    array<string>    **参数解释**
    统计值名称
    **取值范围**
    - last:当前值
    - max:最大值
    - min:最小值
    - avg:平均值
    - sum:求和值
  properties.thresholds.[N].threshold
    number    **参数解释**
    监控视图辅助线的阈值
    **取值范围**
    最小值为0，最大值为2147483647
  properties.thresholds.[N].threshold_color
    string    **参数解释**
    监控视图辅助线的颜色       
    **取值范围**
    - "#B50E65":紫色
    - "#F23030":红色
    - "#FF8800":橙色
    - "#F2E70C":黄色
  properties.is_all_compare_enable
    boolean    **参数解释**
    同比环比总开关是否生效
    **取值范围**
    - true:生效
    - false:不生效
  location.top
    integer    **参数解释**
    监控视图的上坐标             
    **取值范围**
    最小值为0，最大值为2147483647
  location.left
    integer    **参数解释**
    监控视图的左坐标             
    **取值范围**
    最小值为0，最大值为9
  location.width
    integer    **参数解释**
    监控视图图表宽度              
    **取值范围**
    最小值为3，最大值为12
  location.height
    integer    **参数解释**
    监控视图图表高度            
    **取值范围**
    最小值为3，最大值为2147483647
  unit
    string    **参数解释**
    单位
    **取值范围**
    长度为[0,32]个字符
  create_time
    integer    **参数解释**
    监控看板创建时间
    **取值范围**
    最小值为1111111111111，最大值为9999999999999
```

## 输出示例

### 成功响应示例（HTTP 200）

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
    "description": "简单的示例",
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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
