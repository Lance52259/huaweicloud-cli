# ListEvents

该接口用于查询对应用户的事件、告警。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目id。
    - 查询单个企业项目下实例，填写企业项目id。
    - 查询所有企业项目下实例，填写“all_granted_eps”。
  --limit
    optional    integer    query    不填默认值为1000
  --marker
    optional    string    query    分页标记，初始为0，后续值为返回体中的next_marker
  --type
    optional    string    query    查询类型。type=active_alert代表查询活动告警，type=history_alert代表查询历史告警。不传或者传其他值则返回指定查询条件的所有信息。
  --time_range
    required    string    body    查询时间范围，主要用于解决客户端时间和服务端时间不一致情况下，查询最近N分钟的数据。另可用于精确查询某一段时间的数据。
    
    例如：
    
    - -1.-1.60(表示最近60分钟)，不管当前客户端是什么时间，都以服务端时间为准查询最近60分钟。
    
    - 1650852000000.1650852300000.5(表示GMT+8 2022-04-25 10:00:00至2022-04-25
    10:05:00指定的5分钟)
    
    格式如下：
    
    startTimeInMillis.endTimeInMillis.durationInMinutes
    
    参数解释：
    
    - startTimeInMillis: 查询的开始时间，格式为UTC毫秒，如果指定为-1，服务端将按(endTimeInMillis - durationInMinutes * 60 * 1000)计算开始时间。例如-1.1650852300000.5，则相当于1650852000000.1650852300000.5。
    - endTimeInMillis: 查询的结束时间，格式为UTC毫秒，如果指定为-1，服务端将按(startTimeInMillis + durationInMinutes * 60 * 1000)计算结束时间。如果计算出的结束时间大于当前系统时间,则使用当前系统时间。例如1650852000000.-1.5，则相当于1650852000000.1650852300000.5。
    - durationInMinutes：查询时间的跨度分钟数。 取值范围大于0并且大于等于(endTimeInMillis - startTimeInMillis) / (60 * 1000) - 1。当开始时间与结束时间都设置为-1时，系统会将结束时间设置为当前时间UTC毫秒值，并按(endTimeInMillis - durationInMinutes * 60 * 1000)计算开始时间。如：-1.-1.60(表示最近60分钟)。
    
    约束与限制：
    
    单次请求中，查询时长与周期需要满足以下条件: durationInMinutes * 60 / period <= 1440。
  --metadata_relation.[N].key
    optional    string    body    指定查询字段的key，对应metadata里面的key 。当metadata_relation参数不为空时 key参数必填。
  --metadata_relation.[N].relation
    optional    string    body    该条件与其他条件的组合方式。 
    - AND：必须满足所有条件。
    -  OR：可以满足其中一个条件。
    -  NOT：必须不满足所有条件。
  --metadata_relation.[N].value.[N]
    optional    array<string>    body    查询条件中指定key的值。
  --search
    optional    string    body    模糊查询匹配字段，可以为空。如果值不为空，可以模糊匹配。metadata字段为必选字段。
  --sort.order
    optional    string    body    排序方式枚举值。asc代表正序，desc代表倒序。
  --sort.order_by.[N]
    optional    array<string>    body    排序字段列表。会根据列表中定义顺序对返回列表最排序。当sort参数不为空时，order_by参数必填。
  --step
    optional    integer    body    统计步长。毫秒数，例如一分钟则填写为60000。
```

## 请求示例

1. 执行 `hcloud AOM ListEvents/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM ListEvents/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "metadata_relation": [
      {
        "key": "value",
        "relation": "value",
        "value": [
          {}
        ]
      }
    ],
    "search": "value",
    "sort": {
      "order": "value",
      "order_by": [
        {}
      ]
    },
    "step": 1,
    "time_range": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "type": "value"
  }
}
```

```bash
hcloud AOM ListEvents/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  events.[N].starts_at
    integer    事件或者告警产生的时间，CST毫秒级时间戳。
  events.[N].ends_at
    integer    事件或者告警清除的时间，CST毫秒级时间戳，为0时表示未删除。
  events.[N].timeout
    integer    告警自动清除时间。毫秒数，例如一分钟则填写为60000。默认清除时间为3天,对应数字为 4320 * 1000（即：3天 * 24小时 * 60分钟 * 1000毫秒）。
  events.[N].metadata.{*}
    string    事件或者告警的详细信息，为键值对形式。必须字段为：
    
    - event_name：事件或者告警名称,类型为String；
    
    - event_severity：事件级别枚举值。类型为String，四种类型 "Critical", "Major", "Minor",
    "Info"；
    
    - event_type：事件类别枚举值。类型为String，event为告警事件，alarm为普通告警；
    
    - resource_provider：事件对应云服务名称。类型为String；
    
    - resource_type：事件对应资源类型。类型为String；
    
    - resource_id：事件对应资源信息。类型为String。
  events.[N].annotations.{*}
    object    事件或者告警附加字段，可以为空。
  events.[N].attach_rule.{*}
    object    事件或者告警预留字段，为空。
  events.[N].id
    string    事件或者告警id，系统会自动生成，上报无须填写该字段。
  events.[N].event_sn
    string    告警流水号。
  events.[N].arrives_at
    integer    事件到达系统时间，CST毫秒级时间戳。
  events.[N].enterprise_project_id
    string    事件或告警所属企业项目id。
  events.[N].policy.{*}
    object    开放告警策略
  page_info.current_count
    integer    当前页事件、告警总数
  page_info.previous_marker
    string    前一个marker
  page_info.next_marker
    string    下一个marker
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "events": [
    {
      "annotations": {
        "alarm_fix_suggestion_zh_cn": "修复建议",
        "alarm_probableCause_zh_cn": "可能原因",
        "message": "告警详情"
      },
      "arrives_at": 16377362908000,
      "ends_at": 0,
      "enterprise_project_id": "0",
      "event_sn": "1283514476372426755",
      "id": "6775161208461480000",
      "metadata": {
        "event_name": "test",
        "event_severity": "Major",
        "event_type": "alarm",
        "resource_id": "ecs123",
        "resource_provider": "ecs",
        "resource_type": "vm"
      },
      "policy": {},
      "starts_at": 16377362908000,
      "timeout": 60000
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "",
    "previous_marker": "0"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.08032002",
  "error_message": "The request body is illegal",
  "error_type": "SC_BAD_REQUEST"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AOM.0403",
  "error_message": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AOM.0403",
  "error_message": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APM.00000500",
  "error_message": "Internal Server Error",
  "trace_id": null
}
```
### 错误响应示例（HTTP 503）

```json
{
  "error_code": "AOM.0503",
  "error_message": "SC_NOT_IMPLEMENTED",
  "error_type": "SC_NOT_IMPLEMENTED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
