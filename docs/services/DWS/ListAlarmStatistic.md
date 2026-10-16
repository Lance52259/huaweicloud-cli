# ListAlarmStatistic

查询告警统计。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/alarm-statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --time_zone
    optional    string    query    **参数解释**：
    时区信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    GMT+08:00
```

## 请求示例

```bash
hcloud DWS ListAlarmStatistic --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_statistics.[N].date
    string    **参数解释**：
    日期。
    **取值范围**：
    不涉及。
  alarm_statistics.[N].urgent
    string    **参数解释**：
    紧急。
    **取值范围**：
    不涉及。
  alarm_statistics.[N].important
    string    **参数解释**：
    重要。
    **取值范围**：
    不涉及。
  alarm_statistics.[N].minor
    string    **参数解释**：
    次要。
    **取值范围**：
    不涉及。
  alarm_statistics.[N].prompt
    string    **参数解释**：
    提示。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_statistics": [
    {
      "date": "2022-10-21",
      "important": "0",
      "minor": "0",
      "prompt": "0",
      "urgent": "0"
    },
    {
      "date": "2022-10-22",
      "important": "0",
      "minor": "0",
      "prompt": "0",
      "urgent": "0"
    },
    {
      "date": "2022-10-23",
      "important": "0",
      "minor": "0",
      "prompt": "0",
      "urgent": "0"
    },
    {
      "date": "2022-10-24",
      "important": "0",
      "minor": "0",
      "prompt": "0",
      "urgent": "0"
    },
    {
      "date": "2022-10-25",
      "important": "0",
      "minor": "0",
      "prompt": "0",
      "urgent": "0"
    },
    {
      "date": "2022-10-26",
      "important": "0",
      "minor": "0",
      "prompt": "0",
      "urgent": "0"
    },
    {
      "date": "2022-10-27",
      "important": "0",
      "minor": "0",
      "prompt": "0",
      "urgent": "17"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
