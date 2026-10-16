# ListSecurityReportHistoryPeriods

查询安全报告历史统计周期列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/security-report/history-periods`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --subscription_id
    required    string    query    **参数解释：**
    需要查询的订阅id，从“查询安全报告订阅列表”中获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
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
    分页查询的起始位置，表示从第几条记录开始返回（从0开始计数）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud WAF ListSecurityReportHistoryPeriods --cli-profile=profileName --project_id=value --subscription_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    总数，安全报告历史统计周期记录的总条数。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  items.[N].report_id
    string    **参数解释：**
    报告ID，唯一标识历史统计周期对应的安全报告。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  items.[N].subscription_id
    string    **参数解释：**
    订阅ID，关联历史统计周期所属的安全报告订阅。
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "report_id": "b4e80ab721ca43e5bc515746d80c6190",
      "stat_period": {
        "begin_time": 1757433600000,
        "end_time": 1757606399999
      },
      "subscription_id": "88c8dfefe647462ea82f8aa7b03c4183"
    }
  ],
  "total": 1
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
