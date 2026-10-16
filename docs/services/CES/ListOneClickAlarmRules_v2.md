# ListOneClickAlarmRules

查询一键告警关联告警规则列表

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/one-click-alarms/{{one_click_alarm_id}}/alarms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --one_click_alarm_id
    required    string    path    **参数解释**
    一键告警ID
    **约束限制**
    不涉及
    **取值范围**
    长度为1到64字符，只能包含字母数字
    **默认取值**
    不涉及
```

## 请求示例

```bash
hcloud CES ListOneClickAlarmRules/v2 --cli-profile=profileName --project_id=value --one_click_alarm_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarms.[N].alarm_id
    string    **参数解释**：
    告警规则id。    
    **约束限制**：
    不涉及。
    **取值范围**：
    以al开头，后跟22个数字或字母。          
    **默认取值**：
    不涉及。
  alarms.[N].name
    string    **参数解释**：
    告警名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含0-9/a-z/A-Z/_/-或汉字，长度[1，128]个字符。          
    **默认取值**：
    不涉及。
  alarms.[N].description
    string    **参数解释**：
    告警描述。    
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,256]个字符。       
    **默认取值**：
    不涉及。
  alarms.[N].namespace
    string    **参数解释**：
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    不涉及。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**：
    不涉及。
  alarms.[N].policies.[N].alarm_policy_id
    string    **参数解释**：
    告警策略ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,64]个字符，只能包含字母、数字、-
    **默认取值**：
    不涉及。
  alarms.[N].policies.[N].metric_name
    string    **参数解释**：
    资源的监控指标名称，各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-。字符长度最短为1，最大为96。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。        
    **默认取值**：
    不涉及。
  alarms.[N].policies.[N].period
    integer    **参数解释**：
    告警条件判断周期,单位为秒。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值。
    - 0是默认值，事件类告警该字段用0即可。
    - 1代表指标的原始周期，比如RDS监控指标原始周期是60s，表示该RDS指标按60s周期为一个数据点参与告警计算。
    - 300代表指标按5分钟聚合周期为一个数据点参与告警计算。
    - 1200代表指标按20分钟聚合周期为一个数据点参与告警计算。
    - 3600代表指标按1小时聚合周期为一个数据点参与告警计算。
    - 14400代表指标按4小时聚合周期为一个数据点参与告警计算。
    - 86400代表指标按1天聚合周期为一个数据点参与告警计算。
    **默认取值**：
    不涉及。
  alarms.[N].policies.[N].filter
    string    **参数解释**：
    聚合方式。        
    **约束限制**：
    period为1（原始值）时filter字段不生效，默认为average。period大于1时filter才起作用。
    **取值范围**：
    - average：平均值
    - variance：方差
    - min：最小值
    - max：最大值
    - sum：求和
    **默认取值**：
    不涉及。
  alarms.[N].policies.[N].comparison_operator
    string    **参数解释**：
    阈值符号。
    **约束限制**：
    指标告警可以使用的阈值符号有>、>=、<、<=、=、!=、cycle_decrease、cycle_increase、cycle_wave； 事件告警可以使用的阈值符号为>、>=、<、<=、=、!=。
    **取值范围**：
    支持的值为(>|<|>=|<=|=|!=|cycle_decrease|cycle_increase|cycle_wave);cycle_decrease为环比下降,cycle_increase为环比上升,cycle_wave为环比波动。
    **默认取值**：
    不涉及。
  alarms.[N].policies.[N].value
    number    **参数解释**：
    告警阈值。具体阈值取值请参见[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。   
    **约束限制**：
    单一阈值时value和alarm_level配对使用，当hierarchical_value和value同时使用时以hierarchical_value为准。
    **取值范围**：
    最小值为-1.7976931348623157e+108，最大值为1.7976931348623157e+108。          
    **默认取值**：
    不涉及。
  alarms.[N].policies.[N].hierarchical_value.critical
    number    **参数解释**：
    紧急级别的阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **默认取值**：
    不涉及。
  alarms.[N].policies.[N].hierarchical_value.major
    number    **参数解释**：
    重要级别的阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **默认取值**：
    不涉及。
  alarms.[N].policies.[N].hierarchical_value.minor
    number    **参数解释**：
    次要级别的阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **默认取值**：
    不涉及。
  alarms.[N].policies.[N].hierarchical_value.info
    number    **参数解释**：
    提示级别的阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **默认取值**：
    不涉及。
  alarms.[N].policies.[N].unit
    string    **参数解释**：
    数据的单位。   
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,32]个字符。        
    **默认取值**：
    不涉及。
  alarms.[N].policies.[N].count
    integer    **参数解释**：
    告警连续触发次数。    
    **约束限制**：
    不涉及。
    **取值范围**：
    事件告警时参数值为1~180（包括1和180）；指标告警和站点告警时，次数采用枚举值，枚举值分别为：1、2、3、4、5、10、15、30、60、90、120、180。         
    **默认取值**：
    不涉及。
  alarms.[N].policies.[N].suppress_duration
    integer    **参数解释**：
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
  alarms.[N].policies.[N].level
    integer    **参数解释**：
    告警级别。   
    **约束限制**：
    不涉及。
    **取值范围**：
    只能为1、2、3、4。
    - 1：紧急
    - 2：重要
    - 3：次要
    - 4：提示        
    **默认取值**：
    2
  alarms.[N].policies.[N].enabled
    boolean    **参数解释**
    是否启用一键告警
    **约束限制**
    不涉及
    **取值范围**
    - true:开启
    - false：关闭
    **默认取值**
    true
  alarms.[N].policies.[N].selected_unit
    string    **参数解释**：
    用户在页面中选择的指标单位， 用于后续指标数据回显和计算。字符串最大长度为64。   
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,64]个字符。       
    **默认取值**：
    不涉及。
  alarms.[N].resources.[N].resource_group_id
    string    **参数解释**：
    资源分组ID，监控范围为资源分组时，存在该值。
    **取值范围**：
    以rg开头，后跟22个字母或数字。
  alarms.[N].resources.[N].resource_group_name
    string    **参数解释**：
    资源分组名称，监控范围为资源分组时，存在该值。
    **取值范围**：
    长度为[1,128]个字符。
  alarms.[N].resources.[N].dimensions.[N].name
    string    **参数解释**：
    资源维度名称。
    **取值范围**：
    以字母开头，长度为[1,32]个字符。
  alarms.[N].resources.[N].dimensions.[N].value
    string    **参数解释**：
    资源维度值。
    **取值范围**：
    长度为[0,256]个字符。
  alarms.[N].type
    string    **参数解释**：
    告警规则类型
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值。
    - ALL_INSTANCE：针对全部资源的告警规则。
    - RESOURCE_GROUP：针对资源分组的告警规则。
    - MULTI_INSTANCE：针对指定资源的告警规则。
    - EVENT.SYS：系统事件告警规则。
    - EVENT.CUSTOM：自定义事件告警规则。
    - DNSHealthCheck：健康检查告警规则。
    **默认取值**：
    不涉及。
  alarms.[N].enabled
    boolean    **参数解释**：
    是否开启告警规则。    
    **约束限制**：
    不涉及。
    **取值范围**：
    布尔值。
    - true:开启。
    - false:关闭。
    **默认取值**：
    true
  alarms.[N].notification_enabled
    boolean    **参数解释**：
    是否开启告警通知。说明：若notification_enabled为true，对应的alarm_notifications、ok_notifications至少有一个不能为空。   
    **约束限制**：
    不涉及。
    **取值范围**：
    布尔值。
    - true:开启。
    - false:关闭。
    **默认取值**：
    true
  alarms.[N].alarm_notifications.[N].type
    string    **参数解释**：
    通知类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值。
    - notification：通知组或主题订阅。
    - contact：云账号联系人。
    - contactGroup：（已废弃）通知组。
    - autoscaling：AS通知，只在AS中使用。
    - groupwatch：已废弃，不推荐使用。
    - ecsRecovery：已废弃，不推荐使用。
    - iecAction：已废弃，不推荐使用。
    **默认取值**：
    不涉及。
  alarms.[N].alarm_notifications.[N].notification_list.[N]
    array<string>    **参数解释**：
    通知组、通知对象对应的SMN主题URN。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。    
    **默认取值**：
    不涉及。
  alarms.[N].ok_notifications.[N].type
    string    **参数解释**：
    通知类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值。
    - notification：通知组或主题订阅。
    - contact：云账号联系人。
    - contactGroup：（已废弃）通知组。
    - autoscaling：AS通知，只在AS中使用。
    - groupwatch：已废弃，不推荐使用。
    - ecsRecovery：已废弃，不推荐使用。
    - iecAction：已废弃，不推荐使用。
    **默认取值**：
    不涉及。
  alarms.[N].ok_notifications.[N].notification_list.[N]
    array<string>    **参数解释**：
    通知组、通知对象对应的SMN主题URN。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。    
    **默认取值**：
    不涉及。
  alarms.[N].notification_begin_time
    string    **参数解释**：
    告警通知开启时间。如 00:00   
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含数字、“:”，长度为[1,64]个字符。          
    **默认取值**：
    不涉及。
  alarms.[N].notification_end_time
    string    **参数解释**：
    告警通知关闭时间。如 08:00 
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含数字、“:”，长度为[1,64]个字符。          
    **默认取值**：
    不涉及。
  alarms.[N].effective_timezone
    string    **参数解释**：
    时区，形如："GMT-08:00"、"GMT+08:00"、"GMT+0:00"。   
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,16]个字符。          
    **默认取值**：
    不涉及。
  alarms.[N].notification_manner
    string    NOTIFICATION_GROUP(通知组)/TOPIC_SUBSCRIPTION(主题订阅)/NOTIFICATION_POLICY(通知策略)
  alarms.[N].notification_policy_ids.[N]
    array<string>    通知策略ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarms": [
    {
      "alarm_id": "al16558829757444BVVxr999",
      "alarm_notifications": [
        {
          "notification_list": [
            "urn:smn:123"
          ],
          "type": "notification"
        }
      ],
      "description": "hello world",
      "enabled": true,
      "name": "alarm1",
      "namespace": "SYS.ECS",
      "notification_begin_time": "00:00",
      "notification_enabled": true,
      "notification_end_time": "23:59",
      "notification_manner": "NOTIFICATION_POLICY",
      "notification_policy_ids": [
        "np15563156337845e8A2Wv63"
      ],
      "ok_notifications": [
        {
          "notification_list": [
            "urn:smn:123"
          ],
          "type": "notification"
        }
      ],
      "policies": [
        {
          "alarm_policy_id": "alxdxxxdsw12321321",
          "comparison_operator": "\u003e=",
          "count": 100,
          "enabled": true,
          "filter": "max",
          "level": 2,
          "metric_name": "cpu_util",
          "period": 0,
          "suppress_duration": 0,
          "unit": "%",
          "value": 1.7976931348623156e+108
        }
      ],
      "resources": [
        {
          "dimensions": [
            {
              "name": "string",
              "value": "string"
            }
          ]
        }
      ],
      "type": "EVENT.SYS"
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
### 错误响应示例（HTTP 403）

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
