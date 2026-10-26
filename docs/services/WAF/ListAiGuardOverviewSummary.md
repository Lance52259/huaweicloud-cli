# ListAiGuardOverviewSummary

获取指定项目下所有APP的接入数据和防护统计数据，统一返回完整总览数据。
- 时间参数：from/to为时间戳（毫秒），必填
- 时间范围限制：查询时间范围不超过1个月
- 数据来源：ES统计日志中的api_detection_stat结构


- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/aiguard/overview/summary`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --from
    required    integer    query    **参数解释：**
    开始时间戳（毫秒），必填。时间范围不超过1个月
    **约束限制：**
    必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --to
    required    integer    query    **参数解释：**
    结束时间戳（毫秒），必填。时间范围不超过1个月
    **约束限制：**
    必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud WAF ListAiGuardOverviewSummary --cli-profile=profileName --project_id=value --from=1 --to=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    数据条数
  items.[N].project_id
    string    项目ID
  items.[N].text_request_count
    integer    用户输入请求数
  items.[N].image_request_count
    integer    用户输出请求数
  items.[N].access_type_stats.[N].access_type
    string    接入类型（api/waf）
  items.[N].access_type_stats.[N].text_request_count
    integer    用户输入请求数
  items.[N].access_type_stats.[N].image_request_count
    integer    用户输出请求数
  items.[N].category_stats.[N].category_type
    string    防护类型
  items.[N].category_stats.[N].total_count
    integer    累计检测数
  items.[N].category_stats.[N].risk_count
    integer    检出风险数
  items.[N].action_stats.[N].action_type
    string    处置动作类型
  items.[N].action_stats.[N].count
    integer    数量
  items.[N].time_range.from
    integer    开始时间戳（毫秒）
  items.[N].time_range.to
    integer    结束时间戳（毫秒）
  items.[N].active_app_count
    integer    已开启的AI应用数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "access_type_stats": [
        {
          "access_type": "api",
          "image_request_count": 100,
          "text_request_count": 80
        },
        {
          "access_type": "waf",
          "image_request_count": 35,
          "text_request_count": 20
        }
      ],
      "action_stats": [
        {
          "action_type": "ALLOW",
          "count": 100
        },
        {
          "action_type": "BLOCK",
          "count": 20
        },
        {
          "action_type": "OBSERVE",
          "count": 100
        },
        {
          "action_type": "MASK",
          "count": 10
        },
        {
          "action_type": "SAFE_ANSWER",
          "count": 5
        }
      ],
      "category_stats": [
        {
          "category_type": "CONTENT_COMPLIANCE",
          "risk_count": 15,
          "total_count": 20
        },
        {
          "category_type": "PROMPT_INJECTION",
          "risk_count": 15,
          "total_count": 20
        },
        {
          "category_type": "SENSITIVE_CONTENT",
          "risk_count": 0,
          "total_count": 0
        },
        {
          "category_type": "ABUSE",
          "risk_count": 30,
          "total_count": 200
        },
        {
          "category_type": "TOPIC",
          "risk_count": 10,
          "total_count": 50
        }
      ],
      "image_request_count": 135,
      "project_id": "project_id_23456",
      "text_request_count": 100,
      "time_range": {
        "from": 1779494400000,
        "to": 1780185599000
      }
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
