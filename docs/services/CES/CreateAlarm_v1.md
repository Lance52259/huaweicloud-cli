# CreateAlarm

创建一条告警规则。创建告警规则V1接口只支持配置单资源单策略规则，建议使用“[创建告警规则（推荐）](CreateAlarmRules.xml)”与前端功能配套使用。

- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`POST /V1.0/{{project_id}}/alarms`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_name
    required    string    body    **参数解释**：
    告警名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含0-9/a-z/A-Z/_/-或汉字，长度1-128。
    **默认取值**：
    不涉及。
  --condition.comparison_operator
    required    string    body    **参数解释**：
    阈值符号。
    **约束限制**：
    指标告警可以使用的阈值符号有>、>=、<、<=、=、!=、cycle_decrease、cycle_increase、cycle_wave； 事件告警可以使用的阈值符号为>、>=、<、<=、=、!=。
    **取值范围**：
    支持的值为(>|<|>=|<=|=|!=|cycle_decrease|cycle_increase|cycle_wave);cycle_decrease为环比下降,cycle_increase为环比上升,cycle_wave为环比波动。
  --condition.count
    required    integer    body    **参数解释**：
    触发告警的连续发生次数。
    **约束限制**：
    不涉及。
    **取值范围**：
    整数，取值范围[1, 5]。
    **默认取值**：
    不涉及。
  --condition.filter
    required    string    body    **参数解释**：
    数据聚合的方式。
    **约束限制**：
    period为1（原始值）时，filter字段不生效，参数值默认为average。period大于1时filter才起作用。
    **取值范围**：
    支持 average、variance、min、max、sum。
    - average： 平均值
    - variance：方差
    - min：最小值
    - max：最大值
    - sum：求和
    **默认取值**：
    不涉及。
  --condition.period
    required    integer    body    **参数解释**：
    指标周期，单位是秒。如想了解各个云服务的指标原始周期可以参考[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    
    **约束限制**：
    不涉及。
    **取值范围**：
    
    枚举值。
    - 0代表立即触发，仅限事件场景使用。
    - 1代表指标的原始周期，比如RDS监控指标原始周期是60s，表示该RDS指标按60s周期为一个数据点参与告警计算。
    - 300代表指标按5分钟聚合周期为一个数据点参与告警计算。
    - 1200代表指标按20分钟聚合周期为一个数据点参与告警计算。
    - 3600代表指标按1小时聚合周期为一个数据点参与告警计算。
    - 14400代表指标按4小时聚合周期为一个数据点参与告警计算。
    - 86400代表指标按1天聚合周期为一个数据点参与告警计算。
    
    **默认取值**：
     不涉及。
  --condition.value
    required    number    body    **参数解释**：
    告警阈值。具体阈值取值请参见附录中各服务监控指标中取值范围，如[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)中ECS的CPU使用率cpu_util取值范围可配置80。
    **约束限制**：
    单一阈值时value和alarm_level配对使用，当hierarchical_value和value同时使用时以hierarchical_value为准。
    **取值范围**：
    最小值为-1.7976931348623157e+108，最大值为1.7976931348623157e+108。          
    **默认取值**：
    不涉及。
  --metric.metric_name
    required    string    body    **参数解释**：
    资源的监控指标名称。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率；各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_，长度为[1,96]个字符。
    **默认取值**：
    不涉及。
  --metric.namespace
    required    string    body    **参数解释**：
    服务指标命名空间。如：弹性云服务器的命名空间为SYS.ECS，文档数据库的命名空间为SYS.DDS，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    当alarm_type为（EVENT.SYS|EVENT.CUSTOM）时允许为空。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_，字符总长度最短为3，最大为32。
    **默认取值**：
    不涉及。
  --alarm_action_begin_time
    optional    string    body    **参数解释**：
    告警通知开启时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含数字、“:”，长度为[1,64]个字符。
    **默认取值**：
    不涉及。
  --alarm_action_enabled
    optional    boolean    body    **参数解释**：
    该条告警触发时，是否启用告警通知。
    **约束限制**：
    不填默认为true，对应的alarm_actions、ok_actions至少有一个不能为空。若alarm_actions、ok_actions同时存在时，alarm_actions和ok_actions中的notification_list值保持一致。
    **取值范围**：
    布尔值。
    - true：开启告警通知。
    - false：不开启告警通知。
    **默认取值**：
    true
  --alarm_action_end_time
    optional    string    body    **参数解释**：
    告警通知关闭时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含数字、“:”，长度为[1,64]个字符。
    **默认取值**：
    不涉及。
  --alarm_actions.[N].notificationList.[N]
    optional    array<string>    body    **参数解释**：
    通知对象ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。    
    **默认取值**：
    不涉及。
  --alarm_actions.[N].type
    optional    string    body    **参数解释**：
    告警通知类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    取值如下： notification、autoscaling
    - notification：通知组或主题订阅
    - autoscaling：AS通知，只在AS中使用
    **默认取值**：
    不涉及。
  --alarm_description
    optional    string    body    **参数解释**：
    告警描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度[0,256]个字符。
    **默认取值**：
    不涉及。
  --alarm_enabled
    optional    boolean    body    **参数解释**：
    是否启用该条告警。
    **约束限制**：
    不涉及。
    **取值范围**：
    布尔值。
    - true：开启告警。
    - false：不开启告警。
    **默认取值**：
    true
  --alarm_level
    optional    integer    body    **参数解释**：
    告警级别。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能为1、2、3、4。分别对应紧急、重要、次要、提示。
    **默认取值**：
    2
  --alarm_type
    optional    string    body    **参数解释**：
    告警类型。
    **约束限制**：
    针对事件类型的告警时，告警类型为EVENT.SYS（系统事件）或EVENT.CUSTOM（自定义事件）。
    针对资源分组的告警时，告警类型为RESOURCE_GROUP。
    针对指定资源的告警时，告警类型为MULTI_INSTANCE。
    **取值范围**：
    - EVENT.SYS：针对系统事件的告警规则。
    - EVENT.CUSTOM：针对自定义事件的告警规则。
    - RESOURCE_GROUP：针对资源分组的告警规则。
    - MULTI_INSTANCE： 针对指定资源的告警规则。
    **默认取值**：
    不涉及。
  --condition.suppress_duration
    optional    integer    body    **参数解释**：
    告警抑制时间，单位为秒，对应页面上创建告警规则时告警策略最后一个字段，该字段主要为解决告警频繁的问题。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值，只能为0、300、600、900、1800、3600、10800、21600、43200、86400。
    - 0：对于指标类告警，0代表告警一次。对于事件类告警，在立即触发场景中，0代表不抑制；在累计触发场景，0代表只告警一次。
    - 300代表满足告警触发条件后每5分钟告警一次。
    - 600代表满足告警触发条件后每10分钟告警一次。
    - 900代表满足告警触发条件后每15分钟告警一次。
    - 1800代表满足告警触发条件后每30分钟告警一次。
    - 3600代表满足告警触发条件后每60分钟告警一次。
    - 10800代表满足告警触发条件后每3小时告警一次。
    - 21600代表满足告警触发条件后每6小时告警一次。
    - 43200代表满足告警触发条件后每12小时告警一次。
    - 86400代表满足告警触发条件后每一天告警一次。
    **默认取值**：
    不涉及。
  --condition.unit
    optional    string    body    **参数解释**：
    数据的单位。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,32]个字符。
    **默认取值**：
    不涉及。
  --enterprise_project_id
    optional    string    body    **参数解释**：
    企业项目ID。如何查询企业项目ID，请参考[[获取项目ID](https://support.huaweicloud.com/api-ces/ces_03_0057.html)](tag:hc)[[获取项目ID](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0057.html)](tag:hk)[[获取项目ID](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0057.html)](tag:hws_eu)[[获取项目ID](ces_03_0057.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为0或者32个字符。
    **默认取值**：
    0，表示默认的企业项目default。
  --insufficientdata_actions.[N].notificationList.[N]
    optional    array<string>    body    **参数解释**：
    通知对象ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。    
    **默认取值**：
    不涉及。
  --insufficientdata_actions.[N].type
    optional    string    body    **参数解释**：
    告警通知类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    取值如下： notification、autoscaling
    - notification：通知组或主题订阅
    - autoscaling：AS通知，只在AS中使用
    **默认取值**：
    不涉及。
  --metric.dimensions.[N].name
    optional    string    body    **参数解释**：
    监控维度名称，如ECS的维度为instance_id。各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    以字母开头，只能包含字母、数字、“_”、“-”。长度[1,32]个字符。
    **默认取值**：
    不涉及。
  --metric.dimensions.[N].value
    optional    string    body    **参数解释**：
    必填。监控维度取值，例如ECS的ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,256]个字符。
    **默认取值**：
    不涉及。
  --metric.resource_group_id
    optional    string    body    **参数解释**：
    创建告警规则时选择的资源分组ID。
    **约束限制**：
    如果根据资源分组创建告警规则，则resource_group_id不能为空，dimensions中至少指定一个维度信息，name不能为空，且alarm_type值为RESOURCE_GROUP；如：rg1603786526428bWbVmk4rP。
    **取值范围**：
    只能包含字母、数字、“_”，“-”，长度为[0,64]个字符。
    **默认取值**：
    不涉及。
  --ok_actions.[N].notificationList.[N]
    optional    array<string>    body    **参数解释**：
    通知对象ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。    
    **默认取值**：
    不涉及。
  --ok_actions.[N].type
    optional    string    body    **参数解释**：
    告警通知类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    取值如下： notification、autoscaling
    - notification：通知组或主题订阅
    - autoscaling：AS通知，只在AS中使用
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CES CreateAlarm/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES CreateAlarm/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alarm_action_begin_time": "string",
    "alarm_action_enabled": true,
    "alarm_action_end_time": "string",
    "alarm_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "notification"
      }
    ],
    "alarm_description": "string",
    "alarm_enabled": true,
    "alarm_level": 2,
    "alarm_name": "alarm-lxy-rg-RDS",
    "alarm_type": "MULTI_INSTANCE",
    "condition": {
      "comparison_operator": "\u003e=",
      "count": 1,
      "filter": "average",
      "period": 300,
      "suppress_duration": 86400,
      "unit": "%",
      "value": 0
    },
    "enterprise_project_id": 0,
    "insufficientdata_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "notification"
      }
    ],
    "metric": {
      "dimensions": [
        {
          "name": "instance_id",
          "value": "33328f02-3814-422e-b688-bfdba93d4052"
        }
      ],
      "metric_name": "cpu_util",
      "namespace": "SYS.RDS",
      "resource_group_id": "rg1689839544034Me5WJgXrv"
    },
    "ok_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "notification"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CES CreateAlarm/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  alarm_id
    string    告警规则的ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "alarm_id": "al1604473956229Ym1m1Wx6e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
