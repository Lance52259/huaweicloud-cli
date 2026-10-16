# ShowSecurityReportContent

查询安全报告内容

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/security-reports/{{report_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --report_id
    required    string    path    **参数解释：**
    报告ID，请从接口 “查询安全报告发送记录”（ListSecurityReportSendingRecords）中获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --subscription_id
    required    string    query    **参数解释：**
    需要删除的订阅id，从“查询安全报告订阅列表”（ListSecurityReportSubscriptions）中获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud WAF ShowSecurityReportContent --cli-profile=profileName --project_id=value --report_id=value --subscription_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  report_id
    string    **参数解释：**
    报告ID，唯一标识当前查询的安全报告。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  subscription_id
    string    **参数解释：**
    订阅ID，关联当前报告所属的安全报告订阅记录。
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
    报告名称，用于标识当前安全报告的名称。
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
  topic_urn
    string    **参数解释：**
    主题urn，关联报告发送的SMN主题唯一标识。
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
  report_content_info.overview_statistics_list_info.[N].key
    string    **参数解释：**
    统计维度标识（如ACCESS表示访问类统计）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.overview_statistics_list_info.[N].num
    integer    **参数解释：**
    该统计维度的总数量。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.overview_statistics_list_info.[N].top_domains.[N].num
    integer    **参数解释：**
    该域名在对应统计维度下的数量。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.overview_statistics_list_info.[N].top_domains.[N].host
    string    **参数解释：**
    域名标识，包含域名及关联标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.request_statistics_info_list.[N].key
    string    **参数解释：**
    统计维度标识（如ACCESS表示访问类统计）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.request_statistics_info_list.[N].timeline.[N].time
    integer    **参数解释：**
    时间戳（毫秒级），标识统计数据对应的时间点。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.request_statistics_info_list.[N].timeline.[N].num
    integer    **参数解释：**
    该时间点对应统计维度的数量。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.qps_statistics_info.average_info_list.[N].key
    string    **参数解释：**
    统计维度标识（如ACCESS表示访问类统计）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.qps_statistics_info.average_info_list.[N].timeline.[N].time
    integer    **参数解释：**
    时间戳（毫秒级），标识统计数据对应的时间点。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.qps_statistics_info.average_info_list.[N].timeline.[N].num
    integer    **参数解释：**
    该时间点对应统计维度的平均QPS值。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.qps_statistics_info.peak_info_list.[N].key
    string    **参数解释：**
    统计维度标识（如ACCESS表示访问类统计）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.qps_statistics_info.peak_info_list.[N].timeline.[N].time
    integer    **参数解释：**
    时间戳（毫秒级），标识统计数据对应的时间点。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.qps_statistics_info.peak_info_list.[N].timeline.[N].num
    integer    **参数解释：**
    该时间点对应统计维度的峰值QPS值。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.bandwidth_statistics_info.average_info_list.[N].key
    string    **参数解释：**
    统计维度标识（如BANDWIDTH表示带宽类统计）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.bandwidth_statistics_info.average_info_list.[N].timeline.[N].time
    integer    **参数解释：**
    时间戳（毫秒级），标识统计数据对应的时间点。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.bandwidth_statistics_info.average_info_list.[N].timeline.[N].num
    integer    **参数解释：**
    该时间点对应统计维度的平均带宽值。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.bandwidth_statistics_info.peak_info_list.[N].key
    string    **参数解释：**
    统计维度标识（如BANDWIDTH表示带宽类统计）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.bandwidth_statistics_info.peak_info_list.[N].timeline.[N].time
    integer    **参数解释：**
    时间戳（毫秒级），标识统计数据对应的时间点。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.bandwidth_statistics_info.peak_info_list.[N].timeline.[N].num
    integer    **参数解释：**
    该时间点对应统计维度的峰值带宽值。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.response_code_statistics_info.response_source_waf_info_list.[N].key
    string    **参数解释：**
    响应码标识（如504表示网关超时）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.response_code_statistics_info.response_source_waf_info_list.[N].timeline.[N].time
    integer    **参数解释：**
    时间戳（毫秒级），标识统计数据对应的时间点。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.response_code_statistics_info.response_source_waf_info_list.[N].timeline.[N].num
    integer    **参数解释：**
    该时间点WAF返回该响应码的数量。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.response_code_statistics_info.response_source_upstream_info_list.[N].key
    string    **参数解释：**
    响应码标识（如504表示网关超时）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.response_code_statistics_info.response_source_upstream_info_list.[N].timeline.[N].time
    integer    **参数解释：**
    时间戳（毫秒级），标识统计数据对应的时间点。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.response_code_statistics_info.response_source_upstream_info_list.[N].timeline.[N].num
    integer    **参数解释：**
    该时间点上游服务器返回该响应码的数量。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.attack_type_distribution_info_list.[N].key
    string    **参数解释：**
    攻击类型标识（如custom_custom表示精准防护类攻击）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.attack_type_distribution_info_list.[N].num
    integer    **参数解释：**
    该攻击类型的总数量。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.top_attacked_domains_info_list.[N].key
    string    **参数解释：**
    域名标识，包含域名及端口（如*:80表示所有域名的80端口）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_attacked_domains_info_list.[N].num
    integer    **参数解释：**
    该域名被攻击的总次数。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.top_attacked_domains_info_list.[N].web_tag
    string    **参数解释：**
    域名的Web标签，用于标识域名所属业务类型。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_attack_source_ips_info_list.[N].key
    string    **参数解释：**
    攻击源IP地址。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_attack_source_ips_info_list.[N].num
    integer    **参数解释：**
    该IP发起攻击的总次数。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.top_attacked_urls_info_list.[N].key
    string    **参数解释：**
    被攻击的URL路径。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_attacked_urls_info_list.[N].num
    integer    **参数解释：**
    该URL被攻击的总次数。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.top_attacked_urls_info_list.[N].host
    string    **参数解释：**
    该URL所属的域名标识（如*:80表示所有域名的80端口）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_attack_source_locations_info_list.[N].key
    string    **参数解释：**
    攻击源地理位置标识（如unknown表示未知位置）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_attack_source_locations_info_list.[N].num
    integer    **参数解释：**
    该地理位置发起攻击的总次数。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.top_abnormal_urls_info.abnormal_502_info_list.[N].key
    string    **参数解释：**
    返回502错误的URL路径。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_abnormal_urls_info.abnormal_502_info_list.[N].num
    integer    **参数解释：**
    该URL返回502错误的总次数。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.top_abnormal_urls_info.abnormal_502_info_list.[N].host
    string    **参数解释：**
    该URL所属的域名。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_abnormal_urls_info.abnormal_500_info_list.[N].key
    string    **参数解释：**
    返回500错误的URL路径。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_abnormal_urls_info.abnormal_500_info_list.[N].num
    integer    **参数解释：**
    该URL返回500错误的总次数。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.top_abnormal_urls_info.abnormal_500_info_list.[N].host
    string    **参数解释：**
    该URL所属的域名。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_abnormal_urls_info.abnormal_404_info_list.[N].key
    string    **参数解释：**
    返回404错误的URL路径。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_abnormal_urls_info.abnormal_404_info_list.[N].num
    integer    **参数解释：**
    该URL返回404错误的总次数。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.top_abnormal_urls_info.abnormal_404_info_list.[N].host
    string    **参数解释：**
    该URL所属的域名。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  create_time
    integer    **参数解释：**
    创建时间，报告的创建时间。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  stat_period.begin_time
    integer    **参数解释：**
    开始时间，统计周期的起始时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  stat_period.end_time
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
  "report_category": "custom_report",
  "report_id": "b4e80ab721ca43e5bc515746d80c6190",
  "report_name": "www.test.com安全报告",
  "stat_period": {
    "begin_time": 1757433600000,
    "end_time": 1757606399999
  },
  "subscription_id": "88c8dfefe647462ea82f8aa7b03c4183",
  "subscription_type": "message_center"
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
