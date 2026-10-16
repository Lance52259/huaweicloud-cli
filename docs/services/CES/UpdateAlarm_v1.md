# UpdateAlarm

修改告警规则。
告警规则V1接口只支持配置单资源单策略规则，建议使用[批量增加告警规则资源](AddAlarmRuleResources.xml)、[批量删除告警规则资源](DeleteAlarmRuleResources.xml)和[修改告警规则策略(全量修改)](UpdateAlarmRulePolicies.xml)与前端功能配套使用。


- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`PUT /V1.0/{{project_id}}/alarms/{{alarm_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_id
    required    string    path    **参数解释**：
    告警规则ID，
    **约束限制**：
    不涉及。
    **取值范围**：
    以al开头，后跟22位由字母或数字组成的字符串。长度为24个字符。
    **默认取值**：
    不涉及。
  --alarm_action_enabled
    optional    boolean    body    **参数解释**：
    是否开启告警通知
    **约束限制**：
    若alarm_action_enabled为true，对应的alarm_actions、ok_actions至少有一个不能为空。若alarm_actions、ok_actions同时存在时，notificationList值保持一致。
    **取值范围**：
    只能为true、false
    - true: 开启告警通知
    - false：关闭告警通知
    **默认取值**:
    false。
  --alarm_actions.[N].[N].notificationList.[N]
    optional    array<string>    body    **参数解释**：
    通知对象ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。    
    **默认取值**：
    不涉及。
  --alarm_actions.[N].[N].type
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
  --alarm_level
    optional    integer    body    **参数解释**：
    告警级别
    **约束限制**：
    不涉及
    **取值范围**：
    级别为1、2、3、4。
    - 1：紧急
    - 2：重要
    - 3：次要
    - 4：提示
    **默认取值**:
    2
  --alarm_name
    optional    string    body    **参数解释**：
    告警规则名称
    **约束限制**：
    不涉及
    **取值范围**：
    只能包含0-9/a-z/A-Z/_/-或汉字，长度[1, 128]个字符
    **默认取值**：
    不涉及
  --alarm_type
    optional    string    body    **参数解释**：
    告警类型。
    **约束限制**：
    不涉及
    **取值范围**：
    - EVENT.SYS：针对系统事件的告警规则。
    - EVENT.CUSTOM：针对自定义事件的告警规则。
    - RESOURCE_GROUP：针对资源分组的告警规则。
    - MULTI_INSTANCE： 针对指定资源的告警规则。
    **默认取值**：
    不涉及。
  --condition.comparison_operator
    optional    string    body    **参数解释**：
    阈值符号。
    **约束限制**：
    指标告警可以使用的阈值符号有>、>=、<、<=、=、!=、cycle_decrease、cycle_increase、cycle_wave； 事件告警可以使用的阈值符号为>、>=、<、<=、=、!=。
    **取值范围**：
    支持的值为(>|<|>=|<=|=|!=|cycle_decrease|cycle_increase|cycle_wave);cycle_decrease为环比下降,cycle_increase为环比上升,cycle_wave为环比波动。
  --condition.count
    optional    integer    body    **参数解释**：
    触发告警的连续发生次数。
    **约束限制**：
    不涉及。
    **取值范围**：
    整数，取值范围[1, 5]。
    **默认取值**：
    不涉及。
  --condition.filter
    optional    string    body    **参数解释**：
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
    optional    integer    body    **参数解释**：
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
  --condition.value
    optional    number    body    **参数解释**：
    告警阈值。具体阈值取值请参见附录中各服务监控指标中取值范围，如[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)中ECS的CPU使用率cpu_util取值范围可配置80。
    **约束限制**：
    单一阈值时value和alarm_level配对使用，当hierarchical_value和value同时使用时以hierarchical_value为准。
    **取值范围**：
    最小值为-1.7976931348623157e+108，最大值为1.7976931348623157e+108。          
    **默认取值**：
    不涉及。
  --insufficientdata_actions.[N].[N].notificationList.[N]
    optional    array<string>    body    **参数解释**：
    通知对象ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。    
    **默认取值**：
    不涉及。
  --insufficientdata_actions.[N].[N].type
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
  --ok_actions.[N].[N].notificationList.[N]
    optional    array<string>    body    **参数解释**：
    通知对象ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。    
    **默认取值**：
    不涉及。
  --ok_actions.[N].[N].type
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

1. 执行 `hcloud CES UpdateAlarm/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES UpdateAlarm/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_action_enabled": true,
    "alarm_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "value"
      }
    ],
    "alarm_description": "value",
    "alarm_level": 1,
    "alarm_name": "value",
    "alarm_type": "value",
    "condition": {
      "comparison_operator": "value",
      "count": 1,
      "filter": "value",
      "period": 1,
      "suppress_duration": 1,
      "unit": "value",
      "value": 1
    },
    "insufficientdata_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "value"
      }
    ],
    "ok_actions": [
      {
        "notificationList": [
          {}
        ],
        "type": "value"
      }
    ]
  },
  "path": {
    "alarm_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CES UpdateAlarm/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
