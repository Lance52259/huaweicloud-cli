# BatchUpdateWidgets

批量更新监控视图

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/widgets/batch-update`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --[N].group_id
    optional    string    body    **参数解释**
    视图分区id
    **约束限制**
    不涉及
    **取值范围**
    字符串必须以dg开头，后跟22个字母和数字，总长度为24个字符或者为default，default代表不分组
    **默认取值**
    不涉及
  --[N].location.height
    optional    integer    body    **参数解释**
    监控视图图表高度
    **约束限制**
    不涉及
    **取值范围**
    高度的取值范围[3,2147483647]
    **默认取值**
    不涉及
  --[N].location.left
    optional    integer    body    **参数解释**
    监控视图的左坐标
    **约束限制**
    不涉及
    **取值范围**
    坐标的取值范围[0,9]
    **默认取值**
    不涉及
  --[N].location.top
    optional    integer    body    **参数解释**
    监控视图的上坐标
    **约束限制**
    不涉及
    **取值范围**
    坐标的取值范围[0,2147483647]
    **默认取值**
    不涉及
  --[N].location.width
    optional    integer    body    **参数解释**
    监控视图图表宽度
    **约束限制**
    不涉及
    **取值范围**
    宽度的取值范围[3,12]
    **默认取值**
    不涉及
  --[N].metric_display_mode
    optional    string    body    **参数解释**
    指标展示类型
    **约束限制**
    不涉及
    **取值范围**
    枚举值：
    - single 单指标展示
    - multiple 多指标展示
    **默认取值**
    不涉及
  --[N].metrics.[N].alias.[N]
    optional    array<string>    body    **参数解释**
    指标别名
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,128]个字符
    **默认取值**
    不涉及
  --[N].metrics.[N].dimensions.filter_type
    optional    string    body    **参数解释**：
    资源类型。
    **约束限制**
    1、view参数取值为柱状图 条形图 环形柱状图 表格时，filter_type参数不支持指定资源类型
    2、rollup_enable参数为空时，filter_type参数不支持资源分组类型
    **取值范围**：
    - all_instances: 全部资源
    - specific_instances: 指定资源
    - resource_groups：资源分组
    **默认取值**
    不涉及
  --[N].metrics.[N].dimensions.name
    optional    string    body    **参数解释**：
    维度名称。
    **约束限制**
    不涉及
    **取值范围**：
    多维度用逗号分隔，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。必须以字母开头，只能包含0-9/a-z/A-Z/_/-，多维度用","分隔，每个维度的最大长度为32。总长度为[1,131]个字符。目前最大支持4个维度。举例：单维度场景：instance_id；多维度场景：instance_id,disk
    **默认取值**
    不涉及
  --[N].metrics.[N].dimensions.values.[N]
    optional    array<string>    body    **参数解释**：
    维度值。
    **约束限制**
    不涉及
    **取值范围**：
    多维度用逗号分隔，与维度名顺序一一对应，长度为[1,1024]个字符。
    **默认取值**
    不涉及
  --[N].metrics.[N].extra_info.custom_proc_name
    optional    string    body    **参数解释**
    自定义进程名称
    **约束限制**
    不涉及          
    **取值范围**
    长度为[1,250]个字符
    **默认取值**
    不涉及
  --[N].metrics.[N].extra_info.metric_prefix
    optional    string    body    **参数解释**
    指标名称前缀
    **约束限制**
    不涉及          
    **取值范围**
    长度为[1,4096]个字符
    **默认取值**
    不涉及
  --[N].metrics.[N].extra_info.metric_type
    optional    string    body    **参数解释**
    指标类型
    **约束限制**
    不涉及          
    **取值范围**
    长度为[1,32]个字符
    **默认取值**
    不涉及
  --[N].metrics.[N].extra_info.origin_metric_name
    optional    string    body    **参数解释**
    指标名称
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,4096]个字符
    **默认取值**
    不涉及
  --[N].metrics.[N].last_week_compare_enable
    optional    boolean    body    **参数解释**
    是否展示同比（上周同一时间）数据
    **约束限制**
    不涉及
    **取值范围**
    - true:展示
    - false:不展示
    **默认取值**
    不涉及
  --[N].metrics.[N].metric_dimension
    optional    string    body    **参数解释**
    维度名称，多维度用逗号分隔，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。必须以字母开头，只能包含0-9/a-z/A-Z/_/-，多维度用","分隔，每个维度的最大长度为32。总长度为[1,131]个字符。目前最大支持4个维度。举例：单维度场景：instance_id；多维度场景：instance_id,disk。
    **约束限制**
    不涉及          
    **取值范围**
    长度为[1,131]个字符
    **默认取值**
    不涉及
  --[N].metrics.[N].metric_name
    optional    string    body    **参数解释**
    多个指标名称
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,1080]个字符，多个指标名称之间用逗号隔开
    **默认取值**
    不涉及
  --[N].metrics.[N].namespace
    optional    string    body    **参数解释**
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)
    **约束限制**
    不涉及
    **取值范围**
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**
    不涉及
  --[N].metrics.[N].order
    optional    string    body    **参数解释**
    排序字段
    **约束限制**
    不涉及               
    **取值范围**
    - asc:正序
    - desc:倒序
    **默认取值**
    不涉及
  --[N].metrics.[N].rollup_dimension
    optional    string    body    **参数解释**
    聚合维度
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,32]个字符
    **默认取值**
    不涉及
  --[N].metrics.[N].rollup_enable
    optional    boolean    body    **参数解释**
    是否开启聚合
    **约束限制**
    当rollup_enable开启时，rollup_filter和rollup_dimension必填
    **取值范围**
    - true：表示开启聚合
    - false：表示不开启聚合
    **默认取值**
    false
  --[N].metrics.[N].rollup_filter
    optional    string    body    **参数解释**
    聚合规则
    **约束限制**
    当rollup_enable开启时，rollup_filter和rollup_dimension必填
    **取值范围**
    - last:最新值
    - max:最大值
    - min:最小值
    - average:平均值
    - sum:求和值
    **默认取值**
    不涉及
  --[N].metrics.[N].top_num
    optional    integer    body    **参数解释**
    展示数据数量
    **约束限制**
    不涉及                
    **取值范围**
    最小值为1，最大值为200
    **默认取值**
    不涉及
  --[N].metrics.[N].topn_metric_name
    optional    string    body    **参数解释**
    资源的监控指标名称，必须以字母开头，只能包含0-9/a-z/A-Z/_，字符长度最短为1，最大为64；如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率；各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,96]个字符
    **默认取值**
    不涉及
  --[N].metrics.[N].unit
    optional    string    body    **参数解释**
    单位
    **约束限制**
    不涉及
    **取值范围**
    长度为[0,32]个字符
    **默认取值**
    不涉及
  --[N].metrics.[N].y_axis_position
    optional    string    body    **参数解释**
    阈值线所在的Y轴位置
    **约束限制**
    不涉及               
    **取值范围**
    枚举值：
    - left 左Y轴
    - right 右Y轴
    **默认取值**
    不涉及
  --[N].metrics.[N].yesterday_compare_enable
    optional    boolean    body    **参数解释**
    是否展示环比（昨天同一时间）数据
    **约束限制**
    不涉及
    **取值范围**
    - true:展示
    - false:不展示
    **默认取值**
    不涉及
  --[N].properties.description
    optional    string    body    **参数解释**
    监控视图的描述信息
    **约束限制**
    不涉及
    **取值范围**
    信息长度为[0,200]个字符
    **默认取值**
    不涉及
  --[N].properties.filter
    optional    string    body    **参数解释**
    聚合类型
    **约束限制**
    折线图不支持该参数
    **取值范围**
    枚举值：
    - topN topN类型
    **默认取值**
    不涉及
  --[N].properties.is_all_compare_enable
    optional    boolean    body    **参数解释**
    同比环比总开关是否生效
    **约束限制**
    不涉及
    **取值范围**
    - true 生效
    - false 不生效
    **默认取值**
    不涉及
  --[N].properties.last_week_compare_enable
    optional    boolean    body    **参数解释**
    是否展示同比（上周同一时间）数据
    **约束限制**
    不涉及
    **取值范围**
    - true 展示
    - false 不展示
    **默认取值**
    不涉及
  --[N].properties.legend_location
    optional    string    body    **参数解释**
    图例位置标记
    **约束限制**
    表格不支持该参数
    **取值范围**
    枚举值：
    - hide 隐藏图例
    - right 图例放在监控视图右侧
    - bottom 图例放在监控视图底部
    **默认取值**
    不涉及
  --[N].properties.legend_values.[N]
    optional    array<string>    body    **参数解释**
    统计值名称
    **约束限制**
    不涉及
    **取值范围**
    枚举值：
    - last 当前值
    - max 最大值
    - min 最小值
    - avg 平均值
    - sum 求和值
    **默认取值**
    不涉及
  --[N].properties.order
    optional    string    body    **参数解释**
    排序字段
    **约束限制**
    折线图不支持该参数
    **取值范围**
    枚举值：
    - asc 正序
    - desc 倒序
    **默认取值**
    不涉及
  --[N].properties.thresholds.[N].threshold
    optional    number    body    **参数解释**
    监控视图辅助线的阈值
    **约束限制**
    不涉及
    **取值范围**
    最小值为0，最大值为2147483647
    **默认取值**
    不涉及
  --[N].properties.thresholds.[N].threshold_color
    optional    string    body    **参数解释**
    监控视图辅助线的颜色
    **约束限制**
    不涉及          
    **取值范围**
    - "#B50E65":紫色
    - "#F23030":红色
    - "#FF8800":橙色
    - "#F2E70C":黄色
    **默认取值**
    不涉及
  --[N].properties.topN
    optional    integer    body    **参数解释**
    Top值前N个
    **约束限制**
    折线图时表示随机展示的时序数据条数
    **取值范围**
    Top值为[1,2147483647]
    **默认取值**
    不涉及
  --[N].properties.yesterday_compare_enable
    optional    boolean    body    **参数解释**
    是否展示环比（昨天同一时间）数据
    **约束限制**
    不涉及
    **取值范围**
    - true 展示
    - false 不展示
    **默认取值**
    不涉及
  --[N].threshold
    optional    number    body    **参数解释**
    监控视图指标的阈值
    **约束限制**
    不涉及
    **取值范围**
    阈值为[0,1.7976931348623157e+308]
    **默认取值**
    不涉及
  --[N].threshold_enabled
    optional    boolean    body    **参数解释**
    阈值是否展示
    **约束限制**
    不涉及
    **取值范围**
    - true 展示
    - false 不展示
    **默认取值**
    不涉及
  --[N].title
    optional    string    body    **参数解释**
    监控视图标题
    **约束限制**
    不涉及
    **取值范围**
    字符串可以包含中文字符，字母，数字，下划线（_），横线（-），冒号（:），分号（;），左圆括号（(），右圆括号（)），句号（.），波浪线（~）， 中文左括号（（），中文右括号（））长度为[1,128]个字符
    **默认取值**
    不涉及
  --[N].unit
    optional    string    body    **参数解释**
    单位
    **约束限制**
    不涉及
    **取值范围**
    长度为[0,32]个字符
    **默认取值**
    不涉及
  --[N].view
    optional    string    body    **参数解释**
    监控视图图表类型
    **约束限制**
    不涉及
    **取值范围**
    枚举值：
    - bar 条形图
    - line 折线图
    - bar_chart 柱状图
    - table 表格
    - circular_bar 环形柱状图
    - area_chart 面积图
    - gauge 仪表盘
    - stat 数字
    **默认取值**
    不涉及
  --[N].widget_id
    optional    string    body    **参数解释**
    视图id
    **约束限制**
    不涉及
    **取值范围**
    字符串必须以wg开头，后跟22个字母和数字，总长度为24个字符
    **默认取值**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CES BatchUpdateWidgets/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES BatchUpdateWidgets/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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
      "description": "这是一个简单的视图描述",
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
    "view": "bar",
    "widget_id": "wg40rKyIuA6hZ8ejnaxvb5Ps"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CES BatchUpdateWidgets/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  widgets.[N].widget_id
    string    **参数解释**
    视图id
    **取值范围**
    字符串必须以wg开头，后跟22个字母和数字，总长度为24个字符
  widgets.[N].ret_status
    string    **参数解释**
    修改结果
    **取值范围**
    枚举值：
    - successful 成功
    - error 失败
  widgets.[N].error_msg
    string    **参数解释**
    如果失败则返回失败信息
    **取值范围**
    长度为[1,2048]个字符
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "widgets": [
    {
      "ret_status": "successful",
      "widget_id": "wgXXXXXXXXXXXXXXXXXXXXXX"
    },
    {
      "error_msg": "record not found",
      "ret_status": "error",
      "widget_id": "wg9876543210123456789012"
    }
  ]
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
