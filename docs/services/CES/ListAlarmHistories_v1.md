# ListAlarmHistories

查询告警历史列表。

- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/alarm-histories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_id
    optional    string    query    **参数解释**：
    告警规则ID
    **约束限制**：
    不涉及
    **取值范围**：
    以al开头，后跟22位由字母或数字组成的字符串，字符长度为24
    **默认取值**：
    不涉及
  --alarm_level
    optional    integer    query    **参数解释**：
    告警历史的告警级别，值为1,2,3,4
    **约束限制**：
    不涉及
    **取值范围**：
    枚举值：
    - 1：紧急
    - 2：重要
    - 3：次要
    - 4：提示
    **默认取值**：
    不涉及
  --alarm_name
    optional    string    query    **参数解释**：
    告警规则名称
    **约束限制**：
    不涉及
    **取值范围**：
    只能包含0-9/a-z/A-Z/_/-或汉字，长度[1, 128]个字符
    **默认取值**：
    不涉及
  --alarm_status
    optional    string    query    **参数解释**：
    告警状态。
    **约束限制**：
    不涉及
    **取值范围**：
    枚举值：
    - ok：正常
    - alarm：告警
    - insufficient_data：数据不足
    - invalid：已失效
    **默认取值**：
    不涉及
  --from
    optional    string    query    **参数解释**：
    通过时间筛选traces的起始时间(包括传入时间)，为timestamp
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1,13]个字符
    **默认取值**：
    不涉及
  --group_id
    optional    string    query    **参数解释**：
    当前资源所在分组信息
    **约束限制**：
    不涉及。
    **取值范围**：
    以rg开头，后跟22位由字母或数字组成的字符串，字符长度为24
    **默认取值**：
    不涉及
  --limit
    optional    string    query    **参数解释**：
    本次查询的最大条目数
    **约束限制**：
    不涉及。
    **取值范围**：
    取值范围[1,100]
    **默认取值**：
    100
  --namespace
    optional    string    query    **参数解释**：
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    不涉及
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间
    **默认取值**：
    不涉及
  --start
    optional    string    query    **参数解释**：
    分页查询时查询的起始位置，表示从第几条数据开始
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0的整数
    **默认取值**：
    0
  --to
    optional    string    query    **参数解释**：
    通过时间筛选traces的终止时间(包括传入时间)，为timestamp
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1,13]个字符
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CES ListAlarmHistories/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListAlarmHistories/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alarm_id": "value",
    "alarm_level": 1,
    "alarm_name": "value",
    "alarm_status": "value",
    "from": "value",
    "group_id": "value",
    "limit": "value",
    "namespace": "value",
    "start": "value",
    "to": "value"
  }
}
```

```bash
hcloud CES ListAlarmHistories/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_histories.[N].alarm_id
    string    **参数解释**：
    告警规则的ID，如：al1603131199286dzxpqK3Ez。
    **取值范围**：
    字符串长度为24
  alarm_histories.[N].alarm_name
    string    **参数解释**：
    告警规则的名称，如：alarm-test01
    **取值范围**：
    字符串长度在 1 到 128 之间
  alarm_histories.[N].alarm_description
    string    **参数解释**：
    告警规则的描述
    **取值范围**：
    字符串长度在 0 到 256 之间
  alarm_histories.[N].metric.namespace
    string    **参数解释**
    服务命名空间，样例：弹性云服务器的命名空间为SYS.ECS。
    各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**
    不涉及
    **取值范围**
    格式为service.item，service和item以点号拼接组成。
    service和item必须以字母（大写或小写）开头，后面可以跟零个或多个字母（大写或小写）、数字、下划线（_），长度为[3,32]个字符
    **默认取值**
    不涉及
  alarm_histories.[N].metric.metric_name
    string    **参数解释**：
    指标ID，例如弹性云服务器的监控指标CPU使用率，对应的metric_name为cpu_util。各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-；如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。字符串长度为[1,96]。
    **默认取值**：
    不涉及。
  alarm_histories.[N].metric.dimensions.[N].name
    string    **参数解释**
    资源维度，如：弹性云服务器，则维度为instance_id；目前最大支持4个维度，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**
    不涉及
    **取值范围**
    由字母开头，后面可以包含字母、数字、_或-，长度为[1,32]个字符
    **默认取值**
    不涉及
  alarm_histories.[N].metric.dimensions.[N].value
    string    **参数解释**
    资源维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,256]个字符
    **默认取值**
    不涉及
  alarm_histories.[N].condition.comparison_operator
    string    **参数解释**：
    阈值符号。    
    **取值范围**：
    支持的值为(>|<|>=|<=|=|!=|cycle_decrease|cycle_increase|cycle_wave);cycle_decrease为环比下降,cycle_increase为环比上升,cycle_wave为环比波动。
  alarm_histories.[N].condition.count
    integer    **参数解释**：
    触发告警的连续发生次数。
    **取值范围**：
    整数，取值范围[1, 5]。
  alarm_histories.[N].condition.filter
    string    **参数解释**：
    数据聚合的方式。
    **取值范围**：
    支持 average、variance、min、max、sum。
    - average： 平均值
    - variance：方差
    - min：最小值
    - max：最大值
    - sum：求和
  alarm_histories.[N].condition.period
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
  alarm_histories.[N].condition.unit
    string    **参数解释**：
    数据的单位。
    **取值范围**：
    长度为[0,32]个字符。
  alarm_histories.[N].condition.value
    number    **参数解释**：
    告警阈值。具体阈值取值请参见附录中各服务监控指标中取值范围，如[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)中ECS的CPU使用率cpu_util取值范围可配置80。
    **取值范围**：
    最小值为-1.7976931348623157e+108，最大值为1.7976931348623157e+108。
  alarm_histories.[N].condition.suppress_duration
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
  alarm_histories.[N].alarm_level
    integer    **参数解释**：
    告警记录的告警级别。
    **取值范围**：
    枚举值：
    - 1：紧急
    - 2：重要
    - 3：次要
    - 4：提示
  alarm_histories.[N].alarm_type
    string    **参数解释**：
    告警规则类型
    **取值范围**：
    枚举值:
    - ALL_INSTANCE：全部资源指标告警
    - RESOURCE_GROUP：资源分组指标告警
    - MULTI_INSTANCE：指定资源指标告警
    - EVENT.SYS：系统事件告警
    - EVENT.CUSTOM：自定义事件告警
    - DNSHealthCheck：健康检查告警
  alarm_histories.[N].alarm_enabled
    boolean    **参数解释**：
    告警规则是否被启用
    **取值范围**：
    值为true或者false
    - true：开启
    - false：关闭
  alarm_histories.[N].alarm_action_enabled
    boolean    **参数解释**：
    是否发送通知
    **取值范围**：
    值为true或者false
    - true：发送通知
    - false：不发送通知
  alarm_histories.[N].alarm_actions.[N].[N].type
    string    **参数解释**：
    告警通知类型。
    **取值范围**：
    - notification：通知组或主题订阅。
    - autoscaling：AS通知，仅在AS使用。
  alarm_histories.[N].alarm_actions.[N].[N].notificationList.[N]
    array<string>    **参数解释**：
    通知对象ID。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。
  alarm_histories.[N].ok_actions.[N].[N].type
    string    **参数解释**：
    告警通知类型。
    **取值范围**：
    - notification：通知组或主题订阅。
    - autoscaling：AS通知，仅在AS使用。
  alarm_histories.[N].ok_actions.[N].[N].notificationList.[N]
    array<string>    **参数解释**：
    通知对象ID。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。
  alarm_histories.[N].insufficientdata_actions.[N].[N].type
    string    **参数解释**：
    告警通知类型。
    **取值范围**：
    - notification：通知组或主题订阅。
    - autoscaling：AS通知，仅在AS使用。
  alarm_histories.[N].insufficientdata_actions.[N].[N].notificationList.[N]
    array<string>    **参数解释**：
    通知对象ID。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。
  alarm_histories.[N].update_time
    integer    **参数解释**：
    告警状态变更的时间，UNIX时间戳，单位毫秒，如：1603131199000
    **取值范围**：
    不涉及
  alarm_histories.[N].enterprise_project_id
    string    **参数解释**：
    企业项目ID
    **取值范围**：
    只能包含小写字母、数字、“-”、“_”，可以自定义企业项目ID，长度为36个字符。也可以为0（代表默认企业项目ID），all_granted_eps（代表所有企业项目ID）
  alarm_histories.[N].trigger_time
    integer    **参数解释**：
    计算出该条告警历史的时间，UNIX时间戳，单位毫秒，如：1603131199469
    **取值范围**：
    不涉及
  alarm_histories.[N].alarm_status
    string    **参数解释**：
    告警规则的状态
    **取值范围**：
    枚举值：
    - ok：正常
    - alarm：告警
    - insufficient_data：数据不足
    - invalid：已失效
  alarm_histories.[N].datapoints.[N].time
    integer    **参数解释**
    计算出该条告警历史的资源监控数据上报时间，UNIX时间戳，单位毫秒，如：1603131028000。
    **取值范围**：
    不涉及
  alarm_histories.[N].datapoints.[N].value
    number    **参数解释**
    计算出该条告警历史的资源监控数据在该时间点的监控数值，如：7.019。
    **取值范围**：
    具体阈值取值请参见附录中各服务监控指标中取值范围，如“[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)”中ECS的CPU使用率cpu_util取值范围可配置80。最小值为0，最大值为1.7976931348623157e+108。
  alarm_histories.[N].additional_info.resource_id
    string    **参数解释**
    该条告警历史对应的资源ID；如：22d98f6c-16d2-4c2d-b424-50e79d82838f。
    **取值范围**：
    字符串长度最大为128。
  alarm_histories.[N].additional_info.resource_name
    string    **参数解释**
    该条告警历史对应的资源名称；如：ECS-Test01。
    **取值范围**：
    字符串长度最大为128。
  alarm_histories.[N].additional_info.event_id
    string    **参数解释**
    该条告警历史对应的事件监控ID，资源所产生的事件；如：ev16031292300990kKN8p17J。
    **取值范围**：
    字符串长度为24。
  alarm_histories.[N].notification_manner
    string    **参数解释**
    通知方式
    **取值范围**：
    枚举值：
    - NOTIFICATION_POLICY：通知策略
    - NOTIFICATION_GROUP：通知组
    - TOPIC_SUBSCRIPTION：主题订阅
  meta_data.total
    integer    **参数解释**
    查询告警历史返回的总条数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_histories": [
    {
      "additional_info": {
        "event_id": "",
        "resource_id": "",
        "resource_name": ""
      },
      "alarm_action_enabled": false,
      "alarm_actions": [],
      "alarm_description": "",
      "alarm_enabled": false,
      "alarm_id": "al1604473987569z6n6nkpm1",
      "alarm_level": 2,
      "alarm_name": "TC_CES_FunctionBaseline_Alarm_008",
      "alarm_status": "alarm",
      "alarm_type": "",
      "condition": {
        "comparison_operator": "\u003e=",
        "count": 3,
        "filter": "average",
        "period": 1,
        "value": 0
      },
      "datapoints": [
        {
          "time": 1604473860000,
          "value": 0
        },
        {
          "time": 1604473800000,
          "value": 0
        },
        {
          "time": 1604473740000,
          "value": 0
        }
      ],
      "enterprise_project_id": "0",
      "insufficientdata_actions": [],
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
      "ok_actions": [],
      "trigger_time": 1604473987607,
      "update_time": 1604473988000
    }
  ],
  "meta_data": {
    "total": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
