# AddSecurityReport

添加安全报告

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/report/security-report`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --report_name
    required    string    body    **参数解释**：
    报告名称
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-32位
    **默认取值**：
    不涉及
  --display_name
    optional    string    body    **参数解释**：
    主题的显示名
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-256位
    **默认取值**：
    不涉及
  --intrusion_subscriptions.abnormal_login_status
    optional    boolean    body    **参数解释**：
    异地登录是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --intrusion_subscriptions.account_crack_status
    optional    boolean    body    **参数解释**：
    账号破解是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --intrusion_subscriptions.critical_file_change_status
    optional    boolean    body    **参数解释**：
    关键文件变更是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --intrusion_subscriptions.malicious_program_status
    optional    boolean    body    **参数解释**：
    恶意程序是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --intrusion_subscriptions.risky_account_status
    optional    boolean    body    **参数解释**：
    风险账号是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --intrusion_subscriptions.webshell_status
    optional    boolean    body    **参数解释**：
    网站后门是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --logo_id
    optional    string    body    **参数解释**：
    自定义logo的文件ID
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-256位
    **默认取值**：
    不涉及
  --logo_type
    optional    string    body    **参数解释**：
    报告logo类型
    **约束限制**：
    不涉及
    **取值范围**：
    - default：华为logo
    - customize：自定义logo
    
    **默认取值**：
    不涉及
  --overview_subscriptions.dashboard_status
    optional    boolean    body    **参数解释**：
    安全总览是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --overview_subscriptions.host_info_status
    optional    boolean    body    **参数解释**：
    服务器列表是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --overview_subscriptions.risky_distribution_status
    optional    boolean    body    **参数解释**：
    风险分布是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --overview_subscriptions.risky_trend_status
    optional    boolean    body    **参数解释**：
    风险趋势是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --overview_subscriptions.top_account_crack_status
    optional    boolean    body    **参数解释**：
    top5暴力破解来源是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --overview_subscriptions.top_risky_host_status
    optional    boolean    body    **参数解释**：
    top5风险主机是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --report_category
    optional    string    body    **参数解释**：
    报告类别
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  --scans_subscriptions.account_change_history_status
    optional    boolean    body    **参数解释**：
    资产账号变动记录是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --scans_subscriptions.danger_ports_status
    optional    boolean    body    **参数解释**：
    危险开放端口是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --scans_subscriptions.vulnerabilities_statistics_status
    optional    boolean    body    **参数解释**：
    漏洞统计是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --scans_subscriptions.weak_pwd_status
    optional    boolean    body    **参数解释**：
    弱口令是否订阅
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是
    - false：否
    
    **默认取值**：
    不涉及
  --sending_period
    optional    string    body    **参数解释**：
    报告发送的时间段
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  --stat_period.begin_time
    optional    integer    body    **参数解释**：
    开始时间
    **约束限制**：
    不涉及
    **取值范围**：
    最小值0，最大值9223372036854775807，时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算），单位：ms
    **默认取值**：
    不涉及
  --stat_period.end_time
    optional    integer    body    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    最小值0，最大值9223372036854775807，时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算），单位：ms
    **默认取值**：
    不涉及
  --subscription_type
    optional    string    body    **参数解释**：
    订阅的方式
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-64位
    **默认取值**：
    不涉及
  --topic_urn
    optional    string    body    **参数解释**：
    主题URN
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-256位
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS AddSecurityReport --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS AddSecurityReport --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "display_name": "string",
    "intrusion_subscriptions": {
      "abnormal_login_status": true,
      "account_crack_status": true,
      "critical_file_change_status": true,
      "malicious_program_status": true,
      "risky_account_status": true,
      "webshell_status": true
    },
    "logo_id": "string",
    "logo_type": "string",
    "overview_subscriptions": {
      "dashboard_status": true,
      "host_info_status": true,
      "risky_distribution_status": true,
      "risky_trend_status": true,
      "top_account_crack_status": true,
      "top_risky_host_status": true
    },
    "report_category": "string",
    "report_name": "string",
    "scans_subscriptions": {
      "account_change_history_status": true,
      "danger_ports_status": true,
      "vulnerabilities_statistics_status": true,
      "weak_pwd_status": true
    },
    "sending_period": "string",
    "stat_period": {
      "begin_time": 0,
      "end_time": 0
    },
    "subscription_type": "string",
    "topic_urn": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS AddSecurityReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
