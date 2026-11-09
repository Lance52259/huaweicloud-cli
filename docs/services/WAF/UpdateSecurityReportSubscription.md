# UpdateSecurityReportSubscription

修改安全报告的订阅

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/waf/security-report/subscriptions/{{subscription_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --subscription_id
    required    string    path    **参数解释：**
    需要删除的订阅id，从“查询安全报告订阅列表”中获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --report_category
    required    string    body    **参数解释：**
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
  --report_name
    required    string    body    **参数解释：**
    报告名称，设置订阅报告的名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --sending_period
    required    string    body    **参数解释：**
    发送时间段，设置报告的预设发送时间（如morning表示早晨时段）。
    **约束限制：**
    不涉及
    **取值范围：**
    - morning : 00:00~06:00
    - noon : 06:00~12:00
    - afternoon : 12:00~18:00
    - evening : 12:00~18:00
    
    **默认取值：**
    不涉及
  --subscription_type
    required    string    body    **参数解释：**
    订阅类型，接收安全报告的订阅方式（如silent表示静默订阅）。
    **约束限制：**
    不涉及
    **取值范围：**
    - smn_topic : 消息主题
    - silent ： 静默
    - message_center ： 消息中心
    
    **默认取值：**
    不涉及
  --console_url_prefix
    optional    string    body    **参数解释：**
    控制台URL前缀，用于拼接生成报告中相关资源的控制台访问链接
    **格式要求：**
    必须以http://或https://开头的有效URL格式
    **约束限制：**
    仅支持华为云控制台域名及路径
    **默认取值：**
    https://console.huaweicloud.com/console/
  --display_name
    optional    string    body    **参数解释：**
    主题的显示名
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --report_content_subscription.attack_type_distribution_enable
    optional    boolean    body    **参数解释：**
    是否启用攻击类型分布统计（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  --report_content_subscription.bandwidth_statistics_enable
    optional    boolean    body    **参数解释：**
    是否启用带宽统计内容（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  --report_content_subscription.group_by_day_enable
    optional    boolean    body    **参数解释：**
    是否启用按天分组统计（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  --report_content_subscription.overview_statistics_enable
    optional    boolean    body    **参数解释：**
    是否启用总览统计内容（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  --report_content_subscription.qps_statistics_enable
    optional    boolean    body    **参数解释：**
    是否启用QPS统计内容（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  --report_content_subscription.request_statistics_enable
    optional    boolean    body    **参数解释：**
    是否启用请求次数统计内容（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  --report_content_subscription.response_code_statistics_enable
    optional    boolean    body    **参数解释：**
    是否启用响应码统计内容（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  --report_content_subscription.top_attack_source_ips_enable
    optional    boolean    body    **参数解释：**
    是否启用TOP攻击源IP统计（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  --report_content_subscription.top_attack_source_locations_enable
    optional    boolean    body    **参数解释：**
    是否启用TOP攻击源地理位置统计（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  --report_content_subscription.top_attacked_domains_enable
    optional    boolean    body    **参数解释：**
    是否启用TOP被攻击域名统计（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  --report_content_subscription.top_attacked_urls_enable
    optional    boolean    body    **参数解释：**
    是否启用TOP被攻击URL统计（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  --report_content_subscription.top_error_pages_enable
    optional    boolean    body    **参数解释：**
    是否启用TOP错误页面统计（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  --report_status
    optional    string    body    **参数解释：**
    报告开启状态
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --stat_period.begin_time
    optional    integer    body    **参数解释：**
    开始时间，统计周期的起始时间点（毫秒级时间戳）
    **格式要求：**
    符合Unix时间戳规范，精确到毫秒
    **取值范围：**
    1970-01-01 00:00:00 UTC至今的时间戳
  --stat_period.end_time
    optional    integer    body    **参数解释：**
    结束时间，统计周期的终止时间点（毫秒级时间戳）
    **格式要求：**
    符合Unix时间戳规范，精确到毫秒
    **取值范围：**
    大于begin_time且在1970-01-01 00:00:00 UTC至今的时间戳
  --topic_urn
    optional    string    body    **参数解释：**
    主题urn，设置报告发送的SMN主题唯一标识。报告接收方式使用消息主题类型时需要填该参数。
    查询可使用的主题，通过 云日志服务的“查询SMN主题”接口，返回体中的"topic_urn"字段
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF UpdateSecurityReportSubscription --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdateSecurityReportSubscription --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "console_url_prefix": "https://console.huaweicloud.com/console/",
    "display_name": "test",
    "report_category": "daily_report",
    "report_content_subscription": {
      "attack_type_distribution_enable": true,
      "bandwidth_statistics_enable": true,
      "group_by_day_enable": true,
      "overview_statistics_enable": true,
      "qps_statistics_enable": true,
      "request_statistics_enable": true,
      "response_code_statistics_enable": true,
      "top_attack_source_ips_enable": true,
      "top_attack_source_locations_enable": true,
      "top_attacked_domains_enable": true,
      "top_attacked_urls_enable": true,
      "top_error_pages_enable": true
    },
    "report_name": "安全日报-华北4区-业务A",
    "report_status": "string",
    "sending_period": "morning",
    "stat_period": {
      "begin_time": 11111,
      "end_time": 222222
    },
    "subscription_type": "silent",
    "topic_urn": "urn:smn:cn-north-4:0456cf04d6f64725ab02ed5bd2efdfa4:test"
  },
  "path": {
    "project_id": "value",
    "subscription_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF UpdateSecurityReportSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subscription_id
    string    **参数解释：**
    订阅ID，唯一标识当前安全报告订阅。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_id
    string    **参数解释：**
    报告ID，关联当前订阅的最新安全报告唯一标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  sending_period
    string    **参数解释：**
    发送时间段，标识报告的预设发送时间（如morning表示早晨时段）。
    **约束限制：**
    不涉及
    **取值范围：**
    - morning : 00:00~06:00
    - noon : 06:00~12:00
    - afternoon : 12:00~18:00
    - evening : 12:00~18:00
    
    **默认取值：**
    不涉及
  report_name
    string    **参数解释：**
    报告名称，当前安全报告订阅的报告名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_category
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
  report_status
    string    **参数解释：**
    报告开启状态
    **约束限制：**
    不涉及
    **取值范围：**
    - opened：已开启
    - closed：已关闭
    **默认取值：**
    不涉及
  topic_urn
    string    **参数解释：**
    报告接收方式使用消息主题类型时需要填该参数。
    查询可使用的主题，通过 云日志服务的“查询SMN主题”接口，返回体中的"topic_urn"字段
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  subscription_type
    string    **参数解释：**
    订阅类型，接收安全报告的订阅方式（如slient表示静默订阅）。
    **约束限制：**
    不涉及
    **取值范围：**
    - smn_topic : 消息主题
    - silent ： 静默
    - message_center ： 消息中心
    
    **默认取值：**
    不涉及
  report_content_subscription.overview_statistics_enable
    boolean    **参数解释：**
    是否启用总览统计内容（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  report_content_subscription.group_by_day_enable
    boolean    **参数解释：**
    是否启用按天分组统计（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  report_content_subscription.request_statistics_enable
    boolean    **参数解释：**
    是否启用请求次数统计内容（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  report_content_subscription.qps_statistics_enable
    boolean    **参数解释：**
    是否启用QPS统计内容（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  report_content_subscription.bandwidth_statistics_enable
    boolean    **参数解释：**
    是否启用带宽统计内容（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  report_content_subscription.response_code_statistics_enable
    boolean    **参数解释：**
    是否启用响应码统计内容（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  report_content_subscription.attack_type_distribution_enable
    boolean    **参数解释：**
    是否启用攻击类型分布统计（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  report_content_subscription.top_attacked_domains_enable
    boolean    **参数解释：**
    是否启用TOP被攻击域名统计（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  report_content_subscription.top_attack_source_ips_enable
    boolean    **参数解释：**
    是否启用TOP攻击源IP统计（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  report_content_subscription.top_attacked_urls_enable
    boolean    **参数解释：**
    是否启用TOP被攻击URL统计（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  report_content_subscription.top_attack_source_locations_enable
    boolean    **参数解释：**
    是否启用TOP攻击源地理位置统计（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  report_content_subscription.top_error_pages_enable
    boolean    **参数解释：**
    是否启用TOP异常页面统计（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  stat_period.begin_time
    integer    **参数解释：**
    开始时间，订阅报告统计周期的起始时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  stat_period.end_time
    integer    **参数解释：**
    结束时间，订阅报告统计周期的终止时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  is_all_enterprise_project
    boolean    **参数解释：**
    是否是所有企业项目，标识订阅是否适用于当前租户的所有企业项目（true表示适用，false表示仅适用指定项目）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    false
  enterprise_project_id
    string    **参数解释：**
    企业项目ID，订阅关联的企业项目唯一标识（is_all_enterprise_project为false时生效）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  template_eps_id
    string    **参数解释：**
    模板企业项目ID，订阅关联的模板企业项目唯一标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  is_report_created
    boolean    **参数解释：**
    是否已生成报告，标识当前订阅是否已生成过安全报告（true表示已生成，false表示未生成）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    false
  latest_create_time
    integer    **参数解释：**
    最近生成时间，最近一次生成安全报告的时间戳（毫秒级）。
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
  "enterprise_project_id": "enterprise_project_id_a3689dd280f8",
  "is_all_enterprise_project": false,
  "is_report_created": false,
  "latest_create_time": 0,
  "report_category": "daily_report",
  "report_content_subscription": {
    "attack_type_distribution_enable": false,
    "bandwidth_statistics_enable": false,
    "group_by_day_enable": false,
    "overview_statistics_enable": false,
    "qps_statistics_enable": false,
    "request_statistics_enable": false,
    "response_code_statistics_enable": false,
    "top_attack_source_ips_enable": false,
    "top_attack_source_locations_enable": false,
    "top_attacked_domains_enable": false,
    "top_attacked_urls_enable": false,
    "top_error_pages_enable": false
  },
  "report_id": "report_id_e091acbf3882",
  "report_name": "report_name_fb1d7ca750d9",
  "report_status": "opened",
  "sending_period": "morning",
  "stat_period": {
    "begin_time": 0,
    "end_time": 0
  },
  "subscription_id": "ae8ee8e1bd9c4ec88dc02c5e8a72c9b7",
  "subscription_type": "smn_topic",
  "template_eps_id": "template_eps_id_6ad12cb48938",
  "topic_urn": "topic_urn_3bdad7ad545b"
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
