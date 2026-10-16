# ListAlarms

查询告警规则列表，可以指定分页条件限制结果数量，可以指定排序规则。如果用本接口去查询多资源多策略的告警规则，也只能返回告警规则的某个策略，建议使用“[查询告警规则列表（推荐）](ListAlarmRules.xml)”与前端功能配套使用。

- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/alarms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，当查询所有企业项目时，配置为：all_granted_eps。
    当需要查询某个企业项目时，配置为对应的企业项目ID，请参考获[[获取项目ID](https://support.huaweicloud.com/api-ces/ces_03_0057.html)](tag:hc)[[获取项目ID](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0057.html)](tag:hk)[[获取项目ID](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0057.html)](tag:hws_eu)[[获取项目ID](ces_03_0057.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含小写字母、数字、“-”、“_”，长度为36个字符。也可取值0或all_granted_eps。0：代表默认企业项目ID，all_granted_eps：代表所有企业项目ID。
    **默认取值**：
    all_granted_eps
  --limit
    optional    integer    query    **参数解释**：
    用于限制结果数据条数。
    **约束限制**：
    不涉及。
    **取值范围**：
    取值范围(0,100]
    **默认取值**：
    默认值为100
  --order
    optional    string    query    **参数解释**：
    用于标识结果排序方法，按创建时间排序。
    **约束限制**：
    不涉及
    **取值范围**：
    枚举值：
    - asc：升序
    - desc：降序
    **默认取值**：
    desc
  --start
    optional    string    query    **参数解释**：
    分页起始值，内容为alarm_id
    **约束限制**：
    不涉及。
    **取值范围**：
    以al开头，后跟22位字母或数字。字符长度为24
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CES ListAlarms/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListAlarms/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "order": "value",
    "start": "value"
  }
}
```

```bash
hcloud CES ListAlarms/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metric_alarms.[N].alarm_name
    string    **参数解释**：
    告警名称。
    **取值范围**：
    只能包含0-9/a-z/A-Z/_/-或汉字，字符长度为[1,128]。
  metric_alarms.[N].alarm_description
    string    **参数解释**：
    告警描述。
    **取值范围**：
    长度[0,256]个字符。
  metric_alarms.[N].relation_id
    string    **参数解释**：
    告警规则的ID或者资源分组ID。
    **取值范围**：
    不涉及
  metric_alarms.[N].metric.namespace
    string    **参数解释**：
    服务指标命名空间。如：弹性云服务器的命名空间为SYS.ECS，文档数据库的命名空间为SYS.DDS，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_，字符总长度最短为3，最大为32。
  metric_alarms.[N].metric.dimensions.[N].name
    string    **参数解释**：
    监控维度名称，如ECS的维度为instance_id。各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **取值范围**：
    以字母开头，只能包含字母、数字、“_”、“-”。长度[1,32]个字符。
  metric_alarms.[N].metric.dimensions.[N].value
    string    **参数解释**：
    监控维度取值，例如ECS的ID。
    **取值范围**：
    长度为[0,256]个字符。
  metric_alarms.[N].metric.metric_name
    string    **参数解释**：
    资源的监控指标名称。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率；各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_，长度为[1,96]个字符。
  metric_alarms.[N].metric.resource_group_id
    string    **参数解释**：
    创建告警规则时选择的资源分组ID，如：rg1603786526428bWbVmk4rP
    **取值范围**：
    只能包含字母、数字、“-”、“_”，字符长度为[1,64]
  metric_alarms.[N].metric.resource_group_name
    string    **参数解释**：
    创建告警规则时选择的资源分组名称，如：Resource-Group-ECS-01
    **取值范围**：
    字符长度为[0,128]
  metric_alarms.[N].condition.comparison_operator
    string    **参数解释**：
    阈值符号。    
    **取值范围**：
    支持的值为(>|<|>=|<=|=|!=|cycle_decrease|cycle_increase|cycle_wave);cycle_decrease为环比下降,cycle_increase为环比上升,cycle_wave为环比波动。
  metric_alarms.[N].condition.count
    integer    **参数解释**：
    触发告警的连续发生次数。
    **取值范围**：
    整数，取值范围[1, 5]。
  metric_alarms.[N].condition.filter
    string    **参数解释**：
    数据聚合的方式。
    **取值范围**：
    支持 average、variance、min、max、sum。
    - average： 平均值
    - variance：方差
    - min：最小值
    - max：最大值
    - sum：求和
  metric_alarms.[N].condition.period
    integer    **参数解释**：
    指标周期，单位是秒。如想了解各个云服务的指标原始周期可以参考[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)
    **取值范围**：
    枚举值。
    - 0代表立即触发，仅限事件场景使用。
    - 1代表指标的原始周期，比如RDS监控指标原始周期是60s，表示该RDS指标按60s周期为一个数据点参与告警计算。
    - 300代表指标按5分钟聚合周期为一个数据点参与告警计算。
    - 1200代表指标按20分钟聚合周期为一个数据点参与告警计算。
    - 3600代表指标按1小时聚合周期为一个数据点参与告警计算。
    - 14400代表指标按4小时聚合周期为一个数据点参与告警计算。
    - 86400代表指标按1天聚合周期为一个数据点参与告警计算。
  metric_alarms.[N].condition.unit
    string    **参数解释**：
    数据的原始单位。
    **取值范围**：
    长度为[0,32]个字符。
  metric_alarms.[N].condition.selected_unit
    string    **参数解释**：
    用户选择的数据单位。
    **取值范围**：
    长度为[0,32]个字符。
  metric_alarms.[N].condition.value
    number    **参数解释**：
    告警阈值。具体阈值取值请参见附录中各服务监控指标中取值范围，如[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)中ECS的CPU使用率cpu_util取值范围可配置80。
    **取值范围**：
    最小值为-1.7976931348623157e+108，最大值为1.7976931348623157e+108。
  metric_alarms.[N].condition.suppress_duration
    integer    **参数解释**：
    告警抑制时间，单位为秒，对应页面上创建告警规则时告警策略最后一个字段，该字段主要为解决告警频繁的问题。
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
  metric_alarms.[N].alarm_enabled
    boolean    **参数解释**：
    是否启用该条告警。
    **取值范围**：
    布尔值。
    - true:开启。
    - false:关闭。
  metric_alarms.[N].alarm_level
    integer    **参数解释**：
    告警级别。
    **取值范围**：
    取值为1、2、3、4
    - 1：紧急
    - 2：重要
    - 3：次要
    - 4：提示
  metric_alarms.[N].alarm_type
    string    **参数解释**：
    告警类型。
    **取值范围**：
    针对事件类型的告警时，告警类型为EVENT.SYS（系统事件）或EVENT.CUSTOM（自定义事件）。
    针对资源分组的告警时，告警类型为RESOURCE_GROUP。
    针对指定资源的告警时，告警类型为MULTI_INSTANCE。
    - EVENT.SYS：针对系统事件的告警类型
    - EVENT.CUSTOM：针对自定义事件的告警类型
    - RESOURCE_GROUP：针对资源分组的告警类型
    - MULTI_INSTANCE：指定资源的告警类型
  metric_alarms.[N].alarm_action_enabled
    boolean    **参数解释**：
    该条告警触发时，是否开启告警通知。
    **取值范围**：
    布尔值。
    - true：开启告警通知。
    - false：不开启告警通知。
  metric_alarms.[N].ignore_insufficient_data
    boolean    **参数解释**：
    数据不足时，是否产生告警记录(不会发送通知)。
    **取值范围**：
    值为true或者false
    - true：数据不足时，产生告警记录
    - false：数据不足时，不产生告警记录
  metric_alarms.[N].alarm_actions.[N].type
    string    **参数解释**：
    告警通知类型。
    **取值范围**：
    - notification：通知组或主题订阅。
    - autoscaling：AS通知，仅在AS使用。
  metric_alarms.[N].alarm_actions.[N].notificationList.[N]
    array<string>    **参数解释**：
    通知对象ID。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。
  metric_alarms.[N].ok_actions.[N].type
    string    **参数解释**：
    告警通知类型。
    **取值范围**：
    - notification：通知组或主题订阅。
    - autoscaling：AS通知，仅在AS使用。
  metric_alarms.[N].ok_actions.[N].notificationList.[N]
    array<string>    **参数解释**：
    通知对象ID。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。
  metric_alarms.[N].insufficientdata_actions.[N].type
    string    **参数解释**：
    告警通知类型。
    **取值范围**：
    - notification：通知组或主题订阅。
    - autoscaling：AS通知，仅在AS使用。
  metric_alarms.[N].insufficientdata_actions.[N].notificationList.[N]
    array<string>    **参数解释**：
    通知对象ID。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。
  metric_alarms.[N].alarm_action_begin_time
    string    **参数解释**：
    告警规则生效的开始时间，告警规则仅在生效时间内发送通知消息。例如alarm_action_begin_time为8:00，alarm_action_end_time为20:00时，则对应的告警规则仅在08:00-20:00发送通知消息。
    **取值范围**：
    只能包含数字、“:”，长度为[1,64]个字符。
  metric_alarms.[N].alarm_action_end_time
    string    **参数解释**：
    告警规则生效的结束时间，告警规则仅在生效时间内发送通知消息。例如alarm_action_begin_time为8:00，alarm_action_end_time为20:00时，则对应的告警规则仅在08:00-20:00发送通知消息。
    **取值范围**：
    只能包含数字、“:”，长度为[1,64]个字符。
  metric_alarms.[N].effective_timezone
    string    **参数解释**：
    时区，形如："GMT-08:00"、"GMT+08:00"、"GMT+0:00"
    **取值范围**：
    长度为[1,16]个字符。
  metric_alarms.[N].alarm_id
    string    **参数解释**：
    告警规则的ID。
    **取值范围**：
    以al开头，后跟22个数字或字母。字符长度为24
  metric_alarms.[N].update_time
    integer    **参数解释**：
    告警状态变更的时间，UNIX时间戳，单位毫秒。
    **取值范围**
    0 - 9999999999999
  metric_alarms.[N].alarm_state
    string    **参数解释**：
    告警状态。
    **取值范围**：
    只能为ok、alarm、insufficient_data。
    - ok：正常
    - alarm：告警
    - insufficient_data：数据不足
  metric_alarms.[N].enterprise_project_id
    string    **参数解释**：
    企业项目ID。
    **取值范围**：
    只能包含小写字母、数字、“-”、“_”，长度为36个字符。也可取值0或all_granted_eps。0：代表默认企业项目ID，all_granted_eps：代表所有企业项目ID。
  meta_data.count
    integer    **参数解释**：
    当前返回结果条数。
    **取值范围**:
    0 - 2147483647
  meta_data.total
    integer    **参数解释**：
    结果总条数。
    **取值范围**：
    0 - 2147483647
  meta_data.marker
    string    **参数解释**：
    下一个开始的标记，用于分页。如本次查询10条数据，第十条alarm_id为al1441967036681YkazZ0deN，下次start配置为al1441967036681YkazZ0deN可从该alarm_id开始查询。
    **取值范围**：
    1 - 9999
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_data": {
    "count": 1,
    "marker": "",
    "total": 1
  },
  "metric_alarms": [
    {
      "alarm_action_enabled": true,
      "alarm_actions": [
        {
          "notificationList": [
            "urn:smn:southchina:68438a86d98e427e907e0097b7e35d48:sd"
          ],
          "type": "notification"
        }
      ],
      "alarm_description": "",
      "alarm_enabled": true,
      "alarm_id": "al1604473956229Ym1m1Wx6e",
      "alarm_level": 2,
      "alarm_name": "alarm-rp0E",
      "alarm_state": "insufficient_data",
      "alarm_type": "MULTI_INSTANCE",
      "condition": {
        "comparison_operator": "\u003e=",
        "count": 1,
        "filter": "average",
        "period": 300,
        "selected_unit": "",
        "unit": "B/s",
        "value": 6
      },
      "enterprise_project_id": "0",
      "ignore_insufficient_data": false,
      "insufficientdata_actions": [],
      "metric": {
        "dimensions": [
          {
            "name": "instance_id",
            "value": "33328f02-3814-422e-b688-bfdba93d4051"
          }
        ],
        "metric_name": "network_outgoing_bytes_rate_inband",
        "namespace": "SYS.ECS"
      },
      "ok_actions": [
        {
          "notificationList": [
            "urn:smn:southchina:68438a86d98e427e907e0097b7e35d48:sd"
          ],
          "type": "notification"
        }
      ],
      "relation_id": "",
      "update_time": 1604473956000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
