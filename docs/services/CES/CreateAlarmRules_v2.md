# CreateAlarmRules

创建告警规则

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/alarms`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enabled
    required    boolean    body    **参数解释**：
    是否开启告警规则。    
    **约束限制**：
    不涉及。
    **取值范围**：
    布尔值。
    - true:开启。
    - false:关闭。
    **默认取值**：
    true
  --name
    required    string    body    **参数解释**：
    告警名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含0-9/a-z/A-Z/_/-或汉字，长度[1，128]个字符。          
    **默认取值**：
    不涉及。
  --namespace
    required    string    body    **参数解释**：
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。   
    **约束限制**：
    不涉及。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度在 0 到 32个字符之间。       
    **默认取值**：
    不涉及。
  --notification_enabled
    required    boolean    body    **参数解释**：
    是否开启告警通知。说明：若notification_enabled为true，对应的alarm_notifications、ok_notifications至少有一个不能为空。   
    **约束限制**：
    不涉及。
    **取值范围**：
    布尔值。
    - true:开启。
    - false:关闭。
    **默认取值**：
    true
  --resources.[N].[N].name
    required    string    body    **参数解释**：
    资源维度名称，如：弹性云服务器，则维度为instance_id。各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    以字母开头，只能包含字母、数字、“_”、“-”。长度为[1,32]个字符。
    **默认取值**：
    不涉及。
  --type
    required    string    body    **参数解释**：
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
  --alarm_notifications.[N].notification_list.[N]
    optional    array<string>    body    **参数解释**：
    通知组、通知对象对应的SMN主题URN。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。    
    **默认取值**：
    不涉及。
  --alarm_notifications.[N].type
    optional    string    body    **参数解释**：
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
  --alarm_template_id
    optional    string    body    **参数解释**：
    告警规则关联告警模板ID    
    **约束限制**：
    如果传了，告警规则关联的策略会和告警模板策略联动变化。
    **取值范围**：
    以at开头，只包含字母、数字，长度为[2,64]个字符。         
    **默认取值**：
    不涉及。
  --description
    optional    string    body    **参数解释**：
    告警描述。    
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,256]个字符。       
    **默认取值**：
    不涉及。
  --effective_timezone
    optional    string    body    **参数解释**：
    时区，形如："GMT-08:00"、"GMT+08:00"、"GMT+0:00"。   
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,16]个字符。          
    **默认取值**：
    不涉及。
  --enterprise_project_id
    optional    string    body    **参数解释**：
    企业项目ID。    
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含小写字母、数字、“-”。0 代表默认企业项目ID        
    **默认取值**：
    不涉及。
  --notification_begin_time
    optional    string    body    **参数解释**：
    告警通知开启时间。如 00:00   
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含数字、“:”，长度为[1,64]个字符。          
    **默认取值**：
    不涉及。
  --notification_end_time
    optional    string    body    **参数解释**：
    告警通知关闭时间。如 08:00 
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含数字、“:”，长度为[1,64]个字符。          
    **默认取值**：
    不涉及。
  --ok_notifications.[N].notification_list.[N]
    optional    array<string>    body    **参数解释**：
    通知组、通知对象对应的SMN主题URN。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。    
    **默认取值**：
    不涉及。
  --ok_notifications.[N].type
    optional    string    body    **参数解释**：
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
  --policies.[N].comparison_operator
    optional    string    body    **参数解释**：
    阈值符号。
    **约束限制**：
    指标告警可以使用的阈值符号有>、>=、<、<=、=、!=、cycle_decrease、cycle_increase、cycle_wave； 事件告警可以使用的阈值符号为>、>=、<、<=、=、!=。
    **取值范围**：
    支持的值为(>|<|>=|<=|=|!=|cycle_decrease|cycle_increase|cycle_wave);cycle_decrease为环比下降,cycle_increase为环比上升,cycle_wave为环比波动。
    **默认取值**：
    不涉及。
  --policies.[N].count
    optional    integer    body    **参数解释**：
    告警连续触发次数。    
    **约束限制**：
    不涉及。
    **取值范围**：
    事件告警时参数值为1~180（包括1和180）；指标告警和站点告警时，次数采用枚举值，枚举值分别为：1、2、3、4、5、10、15、30、60、90、120、180。         
    **默认取值**：
    不涉及。
  --policies.[N].dimension_name
    optional    string    body    **参数解释**：
    资源维度名称，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。云产品层级的告警规则需要增加namespace和dimension_name，用于指明策略生效的资源归属。
    **约束限制**：
    不涉及。
    **取值范围**：
    目前最大支持4个维度。举例：单维度场景：instance_id；多维度场景：instance_id,disk          
    **默认取值**：
    不涉及。
  --policies.[N].filter
    optional    string    body    **参数解释**：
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
  --policies.[N].hierarchical_value.critical
    optional    number    body    **参数解释**：
    紧急级别的阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **默认取值**：
    不涉及。
  --policies.[N].hierarchical_value.info
    optional    number    body    **参数解释**：
    提示级别的阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **默认取值**：
    不涉及。
  --policies.[N].hierarchical_value.major
    optional    number    body    **参数解释**：
    重要级别的阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **默认取值**：
    不涉及。
  --policies.[N].hierarchical_value.minor
    optional    number    body    **参数解释**：
    次要级别的阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **默认取值**：
    不涉及。
  --policies.[N].level
    optional    integer    body    **参数解释**：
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
  --policies.[N].metric_name
    optional    string    body    **参数解释**：
    资源的监控指标名称，各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-。字符长度最短为1，最大为96。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。        
    **默认取值**：
    不涉及。
  --policies.[N].namespace
    optional    string    body    **参数解释**：
    产品层级规则增加namespace和dimension_name，用于指明生效策略的资源归属。各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    不涉及。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在0到32个字符之间。
    **默认取值**：
    不涉及。
  --policies.[N].period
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
  --policies.[N].suppress_duration
    optional    integer    body    **参数解释**：
    告警抑制时间，单位为秒，对应页面上创建告警规则时告警策略最后一个字段，该字段主要为解决告警频繁的问题。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值，只能为0、300、600、900、1800、3600、10800、21600、43200、86400。
    - 0：对于指标类告警，0代表告警一次，对于事件类告警，在立即触发场景中，0代表不抑制；在累计触发场景，0代表只告警一次。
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
  --policies.[N].unit
    optional    string    body    **参数解释**：
    数据的单位。   
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,32]个字符。        
    **默认取值**：
    不涉及。
  --policies.[N].value
    optional    number    body    **参数解释**：
    告警阈值。具体阈值取值请参见[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。   
    **约束限制**：
    单一阈值时value和alarm_level配对使用，当hierarchical_value和value同时使用时以hierarchical_value为准。
    **取值范围**：
    最小值为-1.7976931348623157e+108，最大值为1.7976931348623157e+108。          
    **默认取值**：
    不涉及。
  --product_name
    optional    string    body    **参数解释**：
    [天翼云、移动云不支持该字段。](tag:ctc,cmcc)创建告警规则，资源层级为云产品时，需要指明规则的云产品名称，一般由"服务命名空间,服务首层维度名称"组成，如"SYS.ECS,instance_id"。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,128]个字符。         
    **默认取值**：
    不涉及。
  --resource_group_id
    optional    string    body    **参数解释**：
    资源分组ID    
    **约束限制**：
    不涉及。 
    **取值范围**：
    以rg开头，后跟22位由字母或数字组成的字符串。长度为[2,24]个字符。      
    **默认取值**：
    不涉及。
  --resource_level
    optional    string    body    **参数解释**：
    [天翼云、移动云不支持该字段。](tag:ctc,cmcc)创建告警规则，需要指定的资源层级。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值。
    - product：云产品类型。
    - dimension：子维度类型。
    **默认取值**：
    子维度。
  --resources.[N].[N].value
    optional    string    body    **参数解释**：
    资源维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,256]个字符。       
    **默认取值**：
    不涉及。
  --tags.[N].key
    optional    string    body    **参数解释**：
    标签名。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度[1,128]个unicode字符。          
    **默认取值**：
    不涉及。
  --tags.[N].value
    optional    string    body    **参数解释**：
    标签值。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,255]个unicode字符。          
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CES CreateAlarmRules/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES CreateAlarmRules/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alarm_notifications": [
      {
        "notification_list": [
          {}
        ],
        "type": "notification"
      }
    ],
    "alarm_template_id": "string",
    "description": "hello world",
    "effective_timezone": "GMT-08:00",
    "enabled": true,
    "enterprise_project_id": "a9d919b7-0456-4bb8-b470-6a23b64f4f7e",
    "name": "alarm1",
    "namespace": "string",
    "notification_begin_time": "00:00",
    "notification_enabled": true,
    "notification_end_time": "23:59",
    "ok_notifications": [
      {
        "notification_list": [
          {}
        ],
        "type": "notification"
      }
    ],
    "policies": [
      {
        "comparison_operator": "\u003e=",
        "count": 5,
        "dimension_name": "instance_id,disk",
        "filter": "sum",
        "hierarchical_value": {
          "critical": 12,
          "info": 4,
          "major": 10,
          "minor": 8
        },
        "level": 0,
        "metric_name": "cpu_util",
        "namespace": "SYS.ECS",
        "period": 0,
        "suppress_duration": 0,
        "unit": "%",
        "value": 0
      }
    ],
    "product_name": "string",
    "resource_group_id": "rg0123456789xxxx",
    "resource_level": "product",
    "resources": [
      {
        "name": "string",
        "value": "string"
      }
    ],
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ],
    "type": "EVENT.SYS"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CES CreateAlarmRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  alarm_id
    string    **参数解释**：
    告警规则id。如 al16558829757444BVVxr999
    **取值范围**：
    以al开头，后跟22个数字或字母。长度为24个字符。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "alarm_id": "alCzk8o9dtSQHtiDgb44Eepw"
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
