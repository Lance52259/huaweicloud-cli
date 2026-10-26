# ListBotMTimeline

查询BotM中bot的请求时间趋势

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/overviews/bot-manager/bot-request-on-timeline`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    integer    query    结束时间
  --start_time
    required    integer    query    开始时间
  --domain
    optional    string    query    域名
  --enterprise_project_id
    optional    string    query    企业项目Id
  --hosts
    optional    array<string>    query    域名
  --region
    optional    string    query    区域
  --site
    optional    string    query    站点
  --tenant_id
    optional    string    query    租户Id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF ListBotMTimeline --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListBotMTimeline --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "hosts": [
      "value1"
    ],
    "region": "value",
    "site": "value",
    "start_time": 1,
    "tenant_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF ListBotMTimeline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  start_time
    integer    **参数解释：**
    统计开始时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  end_time
    integer    **参数解释：**
    统计结束时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  time_span
    integer    **参数解释：**
    时间间隔（如1h表示每小时）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  timelines.[N].datetime
    integer    **参数解释：**
    时间点（如2023-10-01 00:00:00）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  timelines.[N].normal_request_count
    integer    **参数解释：**
    该时间点的正常请求数量
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  timelines.[N].known_bot_matched_count
    integer    **参数解释：**
    该时间点匹配已知bot的请求数量
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  timelines.[N].transparent_matched_count
    integer    **参数解释：**
    该时间点透明检测的请求数量
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  timelines.[N].behavior_matched_count
    integer    **参数解释：**
    该时间点行为检测的请求数量
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "end_time": 1750766400000,
  "start_time": 1749578400000,
  "time_span": 21600000,
  "timelines": [
    {
      "behavior_matched_count": 0,
      "datetime": 1749578400000,
      "known_bot_matched_count": 0,
      "normal_request_count": 0,
      "transparent_matched_count": 0
    }
  ]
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
