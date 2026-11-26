# ShowReportSubscription

查询报告订阅的内容

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/report/report-subscription`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --report_id
    required    integer    query    **参数解释**:
    报告ID
    **约束限制**:
    必填
    **取值范围**:
    最小值0，最大值2147483647
    **默认取值**:
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
```

## 请求示例

```bash
hcloud HSS ShowReportSubscription --cli-profile=profileName --project_id=value --report_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  report_id
    integer    **参数解释**:
    报告ID
    **取值范围**:
    最小值0，最大值2147483647
  report_name
    string    **参数解释**:
    报告名称
    **取值范围**:
    字符长度1-32位
  sending_period
    string    **参数解释**:
    报告发送的时间段
    **取值范围**:
    - morning：0点到6点
    - noon：6点到12点
    - afternoon：12点到18点
    - evening：18点到24点
  report_category
    string    **参数解释**:
    报告类别
    **取值范围**:
    - daily_report：安全日报
    - weekly_report：安全周报
    - monthly_report：安全月报
    - custom_report：自定义报告
  topic_urn
    string    **参数解释**:
    主题urn
    **取值范围**:
    字符长度0-256位
  display_name
    string    **参数解释**:
    主题的显示名
    **取值范围**:
    字符长度0-256位
  logo_type
    string    **参数解释**:
    报告logo类型
    **取值范围**:
    - default：华为logo
    - customize：自定义logo
  logo_id
    string    **参数解释**:
    自定义logo的文件id
    **取值范围**:
    字符长度0-256位
  subscription_type
    string    **参数解释**:
    订阅的方式
    **取值范围**:
    - smn_topic：SMN主题
    - message_center：消息中心
    - silent：无需发送到邮箱
  overview_subscriptions.dashboard_status
    boolean    **参数解释**:
    安全总览
    **取值范围**:
    - true：开启
    - false：关闭
  overview_subscriptions.risky_trend_status
    boolean    **参数解释**:
    风险趋势
    **取值范围**:
    - true：开启
    - false：关闭
  overview_subscriptions.risky_distribution_status
    boolean    **参数解释**:
    风险分布
    **取值范围**:
    - true：开启
    - false：关闭
  overview_subscriptions.top_risky_host_status
    boolean    **参数解释**:
    top5风险主机
    **取值范围**:
    - true：开启
    - false：关闭
  overview_subscriptions.top_account_crack_status
    boolean    **参数解释**:
    top5暴力破解来源
    **取值范围**:
    - true：开启
    - false：关闭
  overview_subscriptions.host_info_status
    boolean    **参数解释**:
    服务器列表来源
    **取值范围**:
    - true：开启
    - false：关闭
  scans_subscriptions.vulnerabilities_statistics_status
    boolean    **参数解释**:
    漏洞统计
    **取值范围**:
    - true：开启
    - false：关闭
  scans_subscriptions.account_change_history_status
    boolean    **参数解释**:
    资产账号变动记录
    **取值范围**:
    - true：开启
    - false：关闭
  scans_subscriptions.danger_ports_status
    boolean    **参数解释**:
    危险开放端口
    **取值范围**:
    - true：开启
    - false：关闭
  scans_subscriptions.weak_pwd_status
    boolean    **参数解释**:
    弱口令
    **取值范围**:
    - true：开启
    - false：关闭
  intrusion_subscriptions.risky_account_status
    boolean    **参数解释**:
    风险账号
    **取值范围**:
    - true：开启
    - false：关闭
  intrusion_subscriptions.abnormal_login_status
    boolean    **参数解释**:
    异地登录
    **取值范围**:
    - true：开启
    - false：关闭
  intrusion_subscriptions.malicious_program_status
    boolean    **参数解释**:
    恶意程序
    **取值范围**:
    - true：开启
    - false：关闭
  intrusion_subscriptions.webshell_status
    boolean    **参数解释**:
    网站后门
    **取值范围**:
    - true：开启
    - false：关闭
  intrusion_subscriptions.account_crack_status
    boolean    **参数解释**:
    账号破解
    **取值范围**:
    - true：开启
    - false：关闭
  intrusion_subscriptions.critical_file_change_status
    boolean    **参数解释**:
    关键文件变更
    **取值范围**:
    - true：开启
    - false：关闭
  stat_period.begin_time
    integer    **参数解释**：
    开始时间
    **取值范围**：
    最小值0，最大值9223372036854775807，时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算），单位：ms
  stat_period.end_time
    integer    **参数解释**：
    结束时间
    **取值范围**：
    最小值0，最大值9223372036854775807，时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算），单位：ms
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "display_name": "DisplayName",
  "intrusion_subscriptions": {
    "abnormal_login_status": false,
    "account_crack_status": false,
    "critical_file_change_status": false,
    "malicious_program_status": false,
    "risky_account_status": false,
    "webshell_status": false
  },
  "logo_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
  "logo_type": "default",
  "overview_subscriptions": {
    "dashboard_status": false,
    "host_info_status": false,
    "risky_distribution_status": false,
    "risky_trend_status": false,
    "top_account_crack_status": false,
    "top_risky_host_status": false
  },
  "report_category": "daily_report",
  "report_id": 10,
  "report_name": "ReportName",
  "scans_subscriptions": {
    "account_change_history_status": false,
    "danger_ports_status": false,
    "vulnerabilities_statistics_status": false,
    "weak_pwd_status": false
  },
  "sending_period": "morning",
  "stat_period": {
    "begin_time": 1615564800000,
    "end_time": 1615564800000
  },
  "subscription_type": "message_center",
  "topic_urn": "TopicUrn"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
