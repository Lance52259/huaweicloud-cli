# ShowAlarmHistoryRecord

获取告警记录历史。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/alarm-history-record`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --limit
    required    integer    query    **参数解释**:
    查询记录数。例如该参数设定为10，则查询结果最多只显示10条记录。
    **约束限制**:
    不涉及。
    **取值范围**:
    [1, 50]
    **默认取值**:
    50
  --offset
    required    integer    query    **参数解释**:
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。例如：该参数指定为1，limit指定为10，则只展示第2-11条数据。
    **约束限制**:
    不涉及。
    **取值范围**:
    [0, 2^31-1]
    **默认取值**:
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
  --start_time
    required    string    query    **参数解释**:
    查询开始时间。
    **约束限制**:
    不涉及。
    **取值范围**:
    格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。最多可以获取最近7天的数据。
    **默认取值**:
    不涉及。
  --level
    optional    integer    query    **参数解释**:
    实例告警等级。
    **约束限制**:
    不涉及。
    **取值范围**:
    - 1：紧急。
    - 2：重要。
    - 3：次要。
    - 4：提示。
    
    **默认取值**:
    1
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ShowAlarmHistoryRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ShowAlarmHistoryRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "level": 1,
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ShowAlarmHistoryRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**：
    总数量。
    **默认取值**：
    不涉及。
  history_records.[N].alarm_id
    string    **参数解释**：
    告警规则ID。
    **取值范围**：
    不涉及。
  history_records.[N].name
    string    **参数解释**：
    告警规则名称。
    **取值范围**：
    不涉及。
  history_records.[N].status
    string    **参数解释**：
    告警记录的状态。
    **取值范围**：
    - ok：正常。
    - alarm：告警。
    - invalid：已失效。
  history_records.[N].alarm_type
    string    **参数解释**：
    告警规则类型。
    **取值范围**：
    - EVENT.SYS：系统事件告警。
    - EVENT.CUSTOM：自定义事件告警。
    - DNSHealthCheck：DNS健康检查告警。
    - RESOURCE_GROUP：资源分组告警。
    - MULTI_INSTANCE：指定资源告警。
  history_records.[N].level
    integer    **参数解释**：
    告警历史的告警级别。
    **取值范围**：
    - 1：紧急。
    - 2：重要。
    - 3：次要。
    - 4：提示。
  history_records.[N].instance_id
    string    **参数解释**：
    实例ID。
    **取值范围**：
    只能由英文字母、数字组成，且长度为36个字符。
  history_records.[N].instance_name
    string    **参数解释**：
    实例名称。
    **取值范围**：
    不涉及。
  history_records.[N].begin_time
    integer    **参数解释**：
    告警开始时间。
    **取值范围**：
    UNIX时间戳，单位毫秒，例如：1603131199000。
  history_records.[N].update_time
    integer    **参数解释**：
    告警规则的最后更新时间。
    **取值范围**：
    UNIX时间戳，单位毫秒，例如：1603131199000。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "history_records": [
    {
      "alarm_id": "al1603131199286dzxpqK3Ez",
      "alarm_type": "EVENT.SYS",
      "begin_time": "2022-06-22T16:38:02+08:00",
      "instance_id": "d8e6ca5a624745bcb546a227aa3ae1cfin14",
      "instance_name": "gauss_test",
      "level": "critical",
      "name": "磁盘资源不足",
      "status": "alarm",
      "update_time": "2022-06-22T16:38:02+08:00"
    },
    {
      "alarm_id": "al1603131199286dzxpqK3Ez",
      "alarm_type": "EVENT.SYS",
      "begin_time": "2022-06-22T16:38:02+08:00",
      "instance_id": "d8e6ca5a624745bcb546a227aa3ae1cfin14",
      "instance_name": "gauss_test",
      "level": "critical",
      "name": "磁盘资源不足",
      "status": "alarm",
      "update_time": "2022-06-22T16:38:02+08:00"
    }
  ],
  "total_count": 50
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
