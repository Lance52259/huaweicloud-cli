# ListAlarmHistories

查询告警记录列表

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/alarm-histories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_id
    optional    array<string>    query    **参数解释**：
    告警ID列表。告警ID：以al开头，后跟22位由字母或数字组成的字符串。
    **约束限制**：
    列表最大长度为50。
  --alarm_type
    optional    string    query    **参数解释**：
    告警类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值
    - event: 查询事件类型告警
    - metric: 查询指标类型告警。
    **默认取值**：
    不涉及。
  --create_time_from
    optional    string    query    **参数解释**：
    查询告警记录的起始创建时间，例如：2022-02-10T10:05:46+08:00。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,64]个字符。
    **默认取值**：
    不涉及。
  --create_time_to
    optional    string    query    **参数解释**：
    查询告警记录的截止创建时间，例如：2022-02-10T10:05:47+08:00。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,64]个字符。
    **默认取值**：
    不涉及。
  --from
    optional    string    query    **参数解释**：
    查询告警记录的起始更新时间，例如：2022-02-10T10:05:46+08:00。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,64]个字符。
    **默认取值**：
    不涉及。
  --level
    optional    integer    query    **参数解释**：
    告警级别。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值。
    - 1：紧急
    - 2：重要
    - 3：次要
    - 4：提示
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页偏移量。
    **约束限制**：
    不涉及。
    **取值范围**：
    整数，最小值为1，最大值为100
    **默认取值**：
    100
  --mask_status
    optional    string    query    **参数解释**：
    告警规则屏蔽状态
    **约束限制**：
    不涉及。
    **取值范围**：
    - UN_MASKED 活跃告警
    - MASKED 屏蔽告警
    **默认取值**：
    不涉及
  --name
    optional    string    query    **参数解释**：
    告警规则名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    最大128字符长度。
    **默认取值**：
    不涉及。
  --namespace
    optional    string    query    **参数解释**：
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    不涉及。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量。
    **约束限制**：
    不涉及。
    **取值范围**：
    整数，最小值为0，最大值为1000000000
    **默认取值**：
    0
  --order_by
    optional    string    query    **参数解释**：
    按关键字排序。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值。
    - first_alarm_time: 告警产生时间
    - update_time: 更新时间
    - alarm_level: 告警级别
    - record_id: 表记录主键
    **默认取值**：
    update_time
  --record_id
    optional    string    query    **参数解释**：
    告警流水号。优化告警流水号生成规则，由之前的 ah1655717086704DEnBrJ999 更改为 ah251222T092004SAD2yARym
    **约束限制**：
    不涉及。
    **取值范围**：
    以ah开头，后跟22位由字母或数字组成的字符串，字符串长度为24。
    **默认取值**：
    不涉及。
  --resource_id
    optional    string    query    **参数解释**：
    告警资源ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    多维度情况按字母升序排列并使用逗号分隔。长度为[0,2048]个字符。
    **默认取值**：
    不涉及。
  --status
    optional    array<string>    query    **参数解释**：
    告警规则状态列表。
    **取值范围**：
    告警规则状态：枚举值。
    - ok：已解决
    - alarm：告警中
    - invalid：已失效
    - insufficient_data: 数据不足
    - ok_manual: 已解决（手动）
    **约束限制**：
    包含的告警规则状态对象数量为[0,3]
  --to
    optional    string    query    **参数解释**：
    查询告警记录的截止更新时间，例如：2022-02-10T10:05:47+08:00。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,64]个字符。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CES ListAlarmHistories/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListAlarmHistories/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alarm_id": [
      "value1"
    ],
    "alarm_type": "value",
    "create_time_from": "value",
    "create_time_to": "value",
    "from": "value",
    "level": 1,
    "limit": 1,
    "mask_status": "value",
    "name": "value",
    "namespace": "value",
    "offset": 1,
    "order_by": "value",
    "record_id": "value",
    "resource_id": "value",
    "status": [
      "value1"
    ],
    "to": "value"
  }
}
```

```bash
hcloud CES ListAlarmHistories/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_histories.[N].record_id
    string    **参数解释**：
    告警流水号。优化告警流水号生成规则，由 ah1655717086704DEnBrJ999 更改为 ah251222T092004SAD2yARym
    **取值范围**：
    以ah开头，后跟22位由字母或数字组成的字符串，字符串长度为24。
  alarm_histories.[N].alarm_id
    string    **参数解释**：
    告警规则ID。
    **取值范围**：
    以al开头，后跟22位的字母或数字。
  alarm_histories.[N].name
    string    **参数解释**：
    告警名称。
    **取值范围**：
    只能包含0-9/a-z/A-Z/_/-或汉字，长度为[1,128]个字符。
  alarm_histories.[N].status
    string    **参数解释**：
    告警规则状态
    **取值范围**：
    枚举值。
    - ok：正常
    - alarm：告警
    - invalid：已失效
    - insufficient_data: 数据不足
    - ok_manual: 手动恢复
  alarm_histories.[N].level
    integer    **参数解释**：
    告警记录的告警级别。
    **取值范围**：
    值为1,2,3,4
    - 1：紧急
    - 2：重要
    - 3：次要
    - 4：提示
  alarm_histories.[N].type
    string    **参数解释**：
    告警规则类型。
    **取值范围**：
    枚举值
    - ALL_INSTANCE：全部资源指标告警
    - RESOURCE_GROUP：资源分组指标告警
    - MULTI_INSTANCE：指定资源指标告警
    - EVENT.SYS：系统事件告警
    - EVENT.CUSTOM：自定义事件告警
    - DNSHealthCheck：健康检查告警
  alarm_histories.[N].action_enabled
    boolean    **参数解释**：
    是否发送通知
    **取值范围**：
    - true：发送通知
    - false：不发送通知
  alarm_histories.[N].begin_time
    string    **参数解释**：
    产生时间,UTC时间
    **取值范围**：
    不涉及。
  alarm_histories.[N].end_time
    string    **参数解释**：
    结束时间，UTC时间
    **取值范围**：
    不涉及。
  alarm_histories.[N].first_alarm_time
    string    **参数解释**：
    第一次告警时间，UTC时间
    **取值范围**：
    不涉及。
  alarm_histories.[N].last_alarm_time
    string    **参数解释**：
    最后一次告警时间，UTC时间。
    **取值范围**：
    不涉及。
  alarm_histories.[N].alarm_recovery_time
    string    **参数解释**：
    告警恢复时间，UTC时间。
    **取值范围**：
    不涉及。
  alarm_histories.[N].metric.namespace
    string    **参数解释**：
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度在 0 到 32个字符之间。
  alarm_histories.[N].metric.metric_name
    string    **参数解释**：
    资源的监控指标名称，各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-。字符长度最短为1，最大为96。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。
  alarm_histories.[N].metric.dimensions.[N].name
    string    **参数解释**：
    资源维度名称，如：弹性云服务器，则维度为instance_id。各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **取值范围**：
    以字母开头，只能包含字母、数字、“_”、“-”。长度为[1,32]个字符。
  alarm_histories.[N].metric.dimensions.[N].value
    string    **参数解释**：
    资源维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。
    **取值范围**：
    字符串长度在 1 到 256 之间。
  alarm_histories.[N].condition.period
    integer    **参数解释**：
    指标周期，单位是秒。如想了解各个云服务的指标原始周期可以参考[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **取值范围**：
    0是默认值，例如事件类告警该字段就用0即可；
    1代表指标的原始周期，比如RDS监控指标原始周期是60s，表示该RDS指标按60s周期为一个数据点参与告警计算；
    300代表指标按5分钟聚合周期为一个数据点参与告警计算；
    1200代表指标按20分钟聚合周期为一个数据点参与告警计算；
    3600代表指标按60分钟聚合周期为一个数据点参与告警计算；
    14400代表指标按4小时聚合周期为一个数据点参与告警计算；
    86400代表指标按1天聚合周期为一个数据点参与告警计算。
  alarm_histories.[N].condition.filter
    string    **参数解释**：
    聚合方式。
    **取值范围**：
    - average：平均值
    - variance：方差
    - min：最小值
    - max：最大值
    - sum：求和
  alarm_histories.[N].condition.comparison_operator
    string    **参数解释**：
    阈值符号。
    **取值范围**：
    枚举值。支持的值为(>|<|>=|<=|=|!=|cycle_decrease|cycle_increase|cycle_wave);cycle_decrease为环比下降,cycle_increase为环比上升,cycle_wave为环比波动。
  alarm_histories.[N].condition.value
    number    **参数解释**：
    告警阈值。
    **取值范围**：
    具体阈值取值请参见附录中各服务监控指标中取值范围，如[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)中ECS的CPU使用率cpu_util取值范围可配置80。最小值为-1.7976931348623157e+108，最大值为1.7976931348623157e+108。
  alarm_histories.[N].condition.unit
    string    **参数解释**：
    数据的单位。
    **取值范围**：
    字符串长度最大为 32。
  alarm_histories.[N].condition.count
    integer    **参数解释**：
    告警连续触发次数。
    **取值范围**：
    [1,180]
  alarm_histories.[N].condition.suppress_duration
    integer    **参数解释**：
    告警抑制时间（告警周期），单位为秒，对应页面上创建告警规则时告警策略最后一个字段，该字段主要为解决告警频繁的问题。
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
  alarm_histories.[N].additional_info.resource_id
    string    **参数解释**：
    该条告警记录对应的资源ID；如：22d98f6c-16d2-4c2d-b424-50e79d82838f。
    **取值范围**：
    长度为[0,128]个字符。
  alarm_histories.[N].additional_info.resource_name
    string    **参数解释**：
    该条告警记录对应的资源名称；如：ECS-Test01。
    **取值范围**：
    长度为[0,128]个字符。
  alarm_histories.[N].additional_info.event_id
    string    **参数解释**：
    该条告警记录对应的事件监控ID，资源所产生的事件；如：ev16031292300990kKN8p17J。
    **取值范围**：
    字符串长度为24。
  alarm_histories.[N].alarm_actions.[N].type
    string    **参数解释**：
    通知类型。
    **取值范围**：
    枚举值。
    - notification：通知组或主题订阅。
    - contact：云账号联系人。
    - contactGroup：（已废弃）通知组。
    - autoscaling：AS通知，只在AS中使用。
    - groupwatch：已废弃，不推荐使用。
    - ecsRecovery：已废弃，不推荐使用。
    - iecAction：已废弃，不推荐使用。
  alarm_histories.[N].alarm_actions.[N].notification_list.[N]
    array<string>    **参数解释**：
    主题的唯一资源标识。
    **取值范围**：
    不涉及。
  alarm_histories.[N].ok_actions.[N].type
    string    **参数解释**：
    通知类型。
    **取值范围**：
    枚举值。
    - notification：通知组或主题订阅。
    - contact：云账号联系人。
    - contactGroup：（已废弃）通知组。
    - autoscaling：AS通知，只在AS中使用。
    - groupwatch：已废弃，不推荐使用。
    - ecsRecovery：已废弃，不推荐使用。
    - iecAction：已废弃，不推荐使用。
  alarm_histories.[N].ok_actions.[N].notification_list.[N]
    array<string>    **参数解释**：
    主题的唯一资源标识。
    **取值范围**：
    不涉及。
  alarm_histories.[N].data_points.[N].time
    string    **参数解释**：
    计算出该条告警记录的资源监控数据上报的UTC时间。
    **取值范围**：
    字符串长度在 1 到 64 之间。
  alarm_histories.[N].data_points.[N].value
    number    **参数解释**：
    计算出该条告警记录的资源监控数据在该时间点的监控数值，如：7.019
    **取值范围**：
    整数，最小值为-1.7976931348623157e+108，最大值为1.7976931348623157e+108
  alarm_histories.[N].mask_status
    string    **参数解释**：
    告警屏蔽状态。
    **取值范围**：
    - MASKED：已屏蔽
    - UN_MASKED：未屏蔽
  count
    integer    **参数解释**：
    告警记录总数。
    **取值范围**：
    [0,2147483647]
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_histories": [
    {
      "action_enabled": false,
      "additional_info": {
        "event_id": "",
        "resource_id": "",
        "resource_name": ""
      },
      "alarm_actions": [],
      "alarm_id": "al1604473987569z6n6nkpm1",
      "alarm_recovery_time": "2024-02-11T08:48:08+08:00",
      "begin_time": "2024-02-11T05:48:08+08:00",
      "condition": {
        "comparison_operator": "\u003e=",
        "count": 3,
        "filter": "average",
        "period": 1,
        "suppress_duration": 3600,
        "unit": "",
        "value": 0
      },
      "data_points": [
        {
          "time": "2022-06-22T16:38:02+08:00",
          "value": 873.1507798960139
        },
        {
          "time": "2022-06-22T16:28:02+08:00",
          "value": 883.1507798960139
        },
        {
          "time": "2022-06-22T16:18:02+08:00",
          "value": 873.4
        }
      ],
      "end_time": "2024-02-11T08:48:08+08:00",
      "first_alarm_time": "2024-02-11T06:48:08+08:00",
      "last_alarm_time": "2024-02-11T08:48:08+08:00",
      "level": 2,
      "mask_status": "UN_MASKED",
      "metric": {
        "dimensions": [
          {
            "name": "bandwidth_id",
            "value": "79a9cc0c-f626-4f15-bf99-a1f184107f88"
          }
        ],
        "metric_name": "downstream_bandwidth",
        "namespace": "SYS.VPC"
      },
      "name": "TC_CES_FunctionBaseline_Alarm_008",
      "ok_actions": [],
      "record_id": "ah251222T092004SAD2yARym",
      "status": "alarm",
      "type": "ALL_INSTANCE"
    }
  ],
  "count": 103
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
