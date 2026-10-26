# ShowSecurityReportContent

查询安全报告内容

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/security-reports/{{report_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
    订阅类型，接收安全报告的订阅方式（如silent表示静默订阅）。
    **约束限制：**
    不涉及
    **取值范围：**
    - smn_topic : 消息主题
    - silent ： 静默
    - message_center ： 消息中心
    
    **默认取值：**
    不涉及
  report_content_info.overview_statistics_info_list.[N].key
    string    **参数解释：**
    统计维度标识（如ACCESS表示访问类统计）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.overview_statistics_info_list.[N].num
    integer    **参数解释：**
    该统计维度的总数量。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.overview_statistics_info_list.[N].block_num
    integer    **参数解释：**
    拦截数量。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    不涉及
  report_content_info.overview_statistics_info_list.[N].only_log_num
    integer    **参数解释：**
    仅记录数量。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    不涉及
  report_content_info.overview_statistics_info_list.[N].top_domains.[N].key
    string    **参数解释：**
    域名标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.overview_statistics_info_list.[N].top_domains.[N].num
    integer    **参数解释：**
    该域名在对应统计维度下的数量。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.overview_statistics_info_list.[N].top_domains.[N].host
    string    **参数解释：**
    域名标识，包含域名及关联标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.overview_statistics_info_list.[N].top_domains.[N].web_tag
    string    **参数解释：**
    域名的Web标签。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.overview_statistics_info_list.[N].top_domains.[N].block_num
    integer    **参数解释：**
    该域名拦截数量。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    不涉及
  report_content_info.overview_statistics_info_list.[N].top_domains.[N].only_log_num
    integer    **参数解释：**
    该域名仅记录数量。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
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
  report_content_info.request_statistics_info_list.[N].timeline.[N].docCountItems.[N].key
    string    **参数解释：**
    统计维度标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.request_statistics_info_list.[N].timeline.[N].docCountItems.[N].doc_count
    integer    **参数解释：**
    该维度的文档计数。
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
  report_content_info.qps_statistics_info.average_info_list.[N].timeline.[N].docCountItems.[N].key
    string    **参数解释：**
    统计维度标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.qps_statistics_info.average_info_list.[N].timeline.[N].docCountItems.[N].doc_count
    integer    **参数解释：**
    该维度的文档计数。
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
  report_content_info.qps_statistics_info.peak_info_list.[N].timeline.[N].docCountItems.[N].key
    string    **参数解释：**
    统计维度标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.qps_statistics_info.peak_info_list.[N].timeline.[N].docCountItems.[N].doc_count
    integer    **参数解释：**
    该维度的文档计数。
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
  report_content_info.bandwidth_statistics_info.average_info_list.[N].timeline.[N].docCountItems.[N].key
    string    **参数解释：**
    统计维度标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.bandwidth_statistics_info.average_info_list.[N].timeline.[N].docCountItems.[N].doc_count
    integer    **参数解释：**
    该维度的文档计数。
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
  report_content_info.bandwidth_statistics_info.peak_info_list.[N].timeline.[N].docCountItems.[N].key
    string    **参数解释：**
    统计维度标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.bandwidth_statistics_info.peak_info_list.[N].timeline.[N].docCountItems.[N].doc_count
    integer    **参数解释：**
    该维度的文档计数。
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
  report_content_info.response_code_statistics_info.response_source_waf_info_list.[N].timeline.[N].docCountItems.[N].key
    string    **参数解释：**
    响应码标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.response_code_statistics_info.response_source_waf_info_list.[N].timeline.[N].docCountItems.[N].doc_count
    integer    **参数解释：**
    该响应码的文档计数。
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
  report_content_info.response_code_statistics_info.response_source_upstream_info_list.[N].timeline.[N].docCountItems.[N].key
    string    **参数解释：**
    响应码标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.response_code_statistics_info.response_source_upstream_info_list.[N].timeline.[N].docCountItems.[N].doc_count
    integer    **参数解释：**
    该响应码的文档计数。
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
  report_content_info.attack_type_distribution_info_list.[N].detail.[N].key
    string    **参数解释：**
    攻击子类型标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.attack_type_distribution_info_list.[N].detail.[N].num
    integer    **参数解释：**
    该攻击子类型的数量。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.attack_type_distribution_info_list.[N].detail.[N].host
    string    **参数解释：**
    域名标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.attack_type_distribution_info_list.[N].detail.[N].web_tag
    string    **参数解释：**
    域名的Web标签。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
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
  report_content_info.top_attacked_domains_info_list.[N].host
    string    **参数解释：**
    域名标识，包含域名及关联标识。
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
  report_content_info.top_attack_source_ips_info_list.[N].host
    string    **参数解释：**
    域名标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_attack_source_ips_info_list.[N].web_tag
    string    **参数解释：**
    域名的Web标签。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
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
  report_content_info.top_attacked_urls_info_list.[N].web_tag
    string    **参数解释：**
    域名的Web标签。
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
  report_content_info.top_attack_source_locations_info_list.[N].host
    string    **参数解释：**
    域名标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_attack_source_locations_info_list.[N].web_tag
    string    **参数解释：**
    域名的Web标签。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_error_pages_info.abnormal_502_info_list.[N].key
    string    **参数解释：**
    返回502错误的URL路径。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_error_pages_info.abnormal_502_info_list.[N].num
    integer    **参数解释：**
    该URL返回502错误的总次数。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.top_error_pages_info.abnormal_502_info_list.[N].host
    string    **参数解释：**
    该URL所属的域名。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_error_pages_info.abnormal_502_info_list.[N].web_tag
    string    **参数解释：**
    域名的Web标签。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_error_pages_info.abnormal_500_info_list.[N].key
    string    **参数解释：**
    返回500错误的URL路径。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_error_pages_info.abnormal_500_info_list.[N].num
    integer    **参数解释：**
    该URL返回500错误的总次数。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.top_error_pages_info.abnormal_500_info_list.[N].host
    string    **参数解释：**
    该URL所属的域名。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_error_pages_info.abnormal_500_info_list.[N].web_tag
    string    **参数解释：**
    域名的Web标签。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_error_pages_info.abnormal_404_info_list.[N].key
    string    **参数解释：**
    返回404错误的URL路径。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_error_pages_info.abnormal_404_info_list.[N].num
    integer    **参数解释：**
    该URL返回404错误的总次数。
    **约束限制：**
    不涉及
    **取值范围：**
    ≥0
    **默认取值：**
    0
  report_content_info.top_error_pages_info.abnormal_404_info_list.[N].host
    string    **参数解释：**
    该URL所属的域名。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  report_content_info.top_error_pages_info.abnormal_404_info_list.[N].web_tag
    string    **参数解释：**
    域名的Web标签。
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
  "create_time": 0,
  "report_category": "daily_report",
  "report_content_info": {
    "attack_type_distribution_info_list": [
      {
        "detail": [
          {
            "host": "host_151017e02999",
            "key": "key_74e22e637cd5",
            "num": 0,
            "web_tag": "web_tag_5298131e3fb0"
          }
        ],
        "key": "key_c4a4b861279a",
        "num": 0
      }
    ],
    "bandwidth_statistics_info": {
      "average_info_list": [
        {
          "key": "key_f31ef9f7d385",
          "timeline": [
            {
              "docCountItems": [
                {
                  "doc_count": 0,
                  "key": "key_06dce1d01528"
                }
              ],
              "num": 0,
              "time": 0
            }
          ]
        }
      ],
      "peak_info_list": [
        {
          "key": "key_0563497743e6",
          "timeline": [
            {
              "docCountItems": [
                {
                  "doc_count": 0,
                  "key": "key_72603c539c4d"
                }
              ],
              "num": 0,
              "time": 0
            }
          ]
        }
      ]
    },
    "overview_statistics_info_list": [
      {
        "block_num": 0,
        "key": "key_92b666f6c8dc",
        "num": 0,
        "only_log_num": 0,
        "top_domains": [
          {
            "block_num": 0,
            "host": "host_1ef4fa949d11",
            "key": "key_da49247b8cca",
            "num": 0,
            "only_log_num": 0,
            "web_tag": "web_tag_3b3c6a9fbf44"
          }
        ]
      }
    ],
    "qps_statistics_info": {
      "average_info_list": [
        {
          "key": "key_33fd41f391f5",
          "timeline": [
            {
              "docCountItems": [
                {
                  "doc_count": 0,
                  "key": "key_29fd7ed7e015"
                }
              ],
              "num": 0,
              "time": 0
            }
          ]
        }
      ],
      "peak_info_list": [
        {
          "key": "key_10a4bcf6b8a8",
          "timeline": [
            {
              "docCountItems": [
                {
                  "doc_count": 0,
                  "key": "key_177b7c412a65"
                }
              ],
              "num": 0,
              "time": 0
            }
          ]
        }
      ]
    },
    "request_statistics_info_list": [
      {
        "key": "key_76cae76a3b56",
        "timeline": [
          {
            "docCountItems": [
              {
                "doc_count": 0,
                "key": "key_4ac1464aedfe"
              }
            ],
            "num": 0,
            "time": 0
          }
        ]
      }
    ],
    "response_code_statistics_info": {
      "response_source_upstream_info_list": [
        {
          "key": "key_0e6faccaf2cb",
          "timeline": [
            {
              "docCountItems": [
                {
                  "doc_count": 0,
                  "key": "key_ec17517cdfe8"
                }
              ],
              "num": 0,
              "time": 0
            }
          ]
        }
      ],
      "response_source_waf_info_list": [
        {
          "key": "key_afaecdde75f3",
          "timeline": [
            {
              "docCountItems": [
                {
                  "doc_count": 0,
                  "key": "key_915dfac64728"
                }
              ],
              "num": 0,
              "time": 0
            }
          ]
        }
      ]
    },
    "top_attack_source_ips_info_list": [
      {
        "host": "host_c39e9c14a5cd",
        "key": "key_1387619eb925",
        "num": 0,
        "web_tag": "web_tag_28e852ff53a2"
      }
    ],
    "top_attack_source_locations_info_list": [
      {
        "host": "host_64acc5dfc073",
        "key": "key_d975ba909bad",
        "num": 0,
        "web_tag": "web_tag_b4328b370cf3"
      }
    ],
    "top_attacked_domains_info_list": [
      {
        "host": "host_a6d71051a9c6",
        "key": "key_d1d53734d6f9",
        "num": 0,
        "web_tag": "web_tag_d741b4e1d46e"
      }
    ],
    "top_attacked_urls_info_list": [
      {
        "host": "host_3b0b63fff9d0",
        "key": "key_c2001ddf0f0a",
        "num": 0,
        "web_tag": "web_tag_ba1cb5cb7c37"
      }
    ],
    "top_error_pages_info": {
      "abnormal_404_info_list": [
        {
          "host": "host_0bd67a5fd347",
          "key": "key_d7953a3bd3a3",
          "num": 0,
          "web_tag": "web_tag_0b9bca6d32e2"
        }
      ],
      "abnormal_500_info_list": [
        {
          "host": "host_23923a6c96b7",
          "key": "key_085d66f96a5b",
          "num": 0,
          "web_tag": "web_tag_d82f29614b09"
        }
      ],
      "abnormal_502_info_list": [
        {
          "host": "host_44a09504b5af",
          "key": "key_e812022da92f",
          "num": 0,
          "web_tag": "web_tag_1ee71c74db63"
        }
      ]
    }
  },
  "report_id": "report_id_42b81f0f5f10",
  "report_name": "report_name_4335e8798c8d",
  "sending_period": "morning",
  "stat_period": {
    "begin_time": 0,
    "end_time": 0
  },
  "subscription_id": "subscription_id_9be3f061b9c8",
  "subscription_type": "smn_topic",
  "topic_urn": "topic_urn_55e97dc48045"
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
