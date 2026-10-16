# ListAlarms

从ces查询告警列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/alarms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --level
    optional    integer    query    告警级别 | 1 - 紧急 2 - 重要 3 - 次要 4 - 提示。
  --limit
    optional    integer    query    分页大小，默认100。
  --offset
    optional    integer    query    分页偏移量。
```

## 请求示例

```bash
hcloud Workspace ListAlarms --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_histories.[N].record_id
    string    告警记录。
  alarm_histories.[N].alarm_id
    string    告警规则ID。
  alarm_histories.[N].name
    string    告警规则的名称。
  alarm_histories.[N].status
    string    告警记录的状态，取值为ok，alarm，invalid； ok为正常，alarm为告警，invalid为已失效。
  alarm_histories.[N].type
    string    告警规则类型 | ALL_INSTANCE为全部资源指标告警， RESOURCE_GROUP为资源分组指标告警， MULTI_INSTANCE为指定资源指标告警， EVENT.SYS为系统事件告警， EVENT.CUSTOM自定义事件告警， DNSHealthCheck为健康检查告警。
  alarm_histories.[N].level
    integer    告警记录的告警级别，值为1,2,3,4；1为紧急，2为重要，3为次要，4为提示。
  alarm_histories.[N].begin_time
    string    产生时间,UTC时间。
  alarm_histories.[N].metric.namespace
    string    查询服务的命名空间。
  alarm_histories.[N].metric.metric_name
    string    资源的监控指标名称。
  alarm_histories.[N].metric.dimensions.[N].name
    string    资源维度。
  alarm_histories.[N].metric.dimensions.[N].value
    string    资源维度值。
  alarm_histories.[N].condition.period
    integer    指标周期，单位是秒； 0是默认值，例如事件类告警该字段就用0即可； 1代表指标的原始周期，比如RDS监控指标原始周期是60s，表示该RDS指标按60s周期为一个数据点参与告警计算；
  alarm_histories.[N].condition.filter
    string    聚合方式, 支持的值为(average|min|max|sum)。
  alarm_histories.[N].condition.comparison_operator
    string    阈值符号,支持的值为(>|<|>=|<=|=|!=|cycle_decrease|cycle_increase|cycle_wave);cycle_decrease为环比下降,cycle_increase为环比上升,cycle_wave为环比波动。
  alarm_histories.[N].condition.value
    number    告警阈值。
  alarm_histories.[N].condition.unit
    string    数据的单位，最大长度为32位。
  alarm_histories.[N].condition.count
    integer    次数。
  alarm_histories.[N].condition.suppress_duration
    integer    告警抑制时间，单位为秒，对应页面上创建告警规则时告警策略最后一个字段，该字段主要为解决告警频繁的问题，0代表不抑制，满足条件即告警；300代表满足告警触发条件后每5分钟告警一次。
  alarm_histories.[N].additional_info.resource_id
    string    该条告警记录对应的资源ID。
  alarm_histories.[N].additional_info.resource_name
    string    该条告警记录对应的资源名称。
  alarm_histories.[N].additional_info.event_id
    string    该条告警记录对应的事件监控ID，资源所产生的事件。
  alarm_histories.[N].data_points.[N].time
    string    计算出该条告警记录的资源监控数据上报的UTC时间。
  alarm_histories.[N].data_points.[N].value
    number    计算出该条告警记录的资源监控数据在该时间点的监控数值。
  count
    integer    告警记录列表总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_histories": [
    {
      "additional_info": {
        "event_id": "ev16031292300990kKN8p17J",
        "resource_id": "22d98f6c-16d2-4c2d-b424-50e79d82838f",
        "resource_name": "ECS-Test01"
      },
      "alarm_id": "al1603131199286dzxpqK3Ez",
      "begin_time": 231025,
      "condition": {
        "comparison_operator": "",
        "count": 10,
        "filter": "average",
        "period": 1,
        "suppress_duration": 300,
        "unit": "percent",
        "value": 0
      },
      "data_points": [
        {
          "time": "string",
          "value": 7.019
        }
      ],
      "level": 1,
      "metric": {
        "dimensions": [
          {
            "name": "instance_id",
            "value": "4270ff17-aba3-4138-89fa-820594c39755"
          }
        ],
        "metric_name": "cpu_util",
        "namespace": "SYS.IES"
      },
      "name": "alarm-test01",
      "record_id": "string",
      "status": "alarm",
      "type": "EVENT.SYS"
    }
  ],
  "count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
