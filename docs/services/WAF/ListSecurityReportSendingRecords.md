# ListSecurityReportSendingRecords

查询安全报告发送记录

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/security-report/sending-records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释：**
    分页查询的单页返回数量，控制每次请求返回的记录条数。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    10
  --offset
    optional    integer    query    **参数解释：**
    偏移量，表示查询该偏移量之后的记录。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --report_category
    optional    string    query    **参数解释：**
    查询的报告类别
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --report_name
    optional    string    query    **参数解释：**
    查询的报告名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF ListSecurityReportSendingRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListSecurityReportSendingRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "report_category": "value",
    "report_name": "value"
  }
}
```

```bash
hcloud WAF ListSecurityReportSendingRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    总数，安全报告发送记录的总条数。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  items.[N].report_id
    string    **参数解释：**
    报告ID，唯一标识该发送记录对应的安全报告。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].subscription_id
    string    **参数解释：**
    订阅ID，关联该发送记录所属的安全报告订阅。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].report_name
    string    **参数解释：**
    报告名称，该发送记录对应的安全报告名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].stat_period.begin_time
    integer    **参数解释：**
    开始时间，统计周期的起始时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].stat_period.end_time
    integer    **参数解释：**
    结束时间，统计周期的终止时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].report_category
    string    **参数解释：**
    报告类别，设置订阅的报告类型（如daily_report表示安全日报）。
    **约束限制：**
    不涉及
    **取值范围：**
    - daily_report : 日报
    - weekly_report ： 周报
    - monthly_report ： 月报
    - custom_report ： 自定义
    
    **默认取值：**
    不涉及
  items.[N].sending_time
    integer    **参数解释：**
    发送时间，该报告实际发送的时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "report_category": "daily_report",
      "report_id": "ef1197d6b9a940768c19b13ff2373f5d",
      "report_name": "testday",
      "sending_time": 1757030706473,
      "stat_period": {
        "begin_time": 1756915200000,
        "end_time": 1757001599999
      },
      "subscription_id": "f299223919aa42a18758126166144825"
    },
    {
      "report_category": "daily_report",
      "report_id": "78717f2e979849cfaa30523f431f1899",
      "report_name": "testday",
      "sending_time": 1751846725603,
      "stat_period": {
        "begin_time": 1751731200000,
        "end_time": 1751817599999
      },
      "subscription_id": "f299223919aa42a18758126166144825"
    }
  ],
  "total": 527
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
