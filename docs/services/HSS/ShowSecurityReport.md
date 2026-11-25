# ShowSecurityReport

查询安全报告详情

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/report/security-report`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --report_id
    required    integer    query    **参数解释**:
    报告ID
    **约束限制**:
    必填
    **取值范围**:
    最小值0，最大值2147483647
    **默认取值**:
    0
  --report_sub_id
    required    integer    query    **参数解释**:
    报告子ID
    **约束限制**:
    必填
    **取值范围**:
    最小值0，最大值2147483647
    **默认取值**:
    0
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
hcloud HSS ShowSecurityReport --cli-profile=profileName --project_id=value --report_id=1 --report_sub_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  report_id
    integer    **参数解释**：
    报告ID
    **取值范围**：
    最小值0，最大值2147483647
  report_sub_id
    integer    **参数解释**：
    报告子ID
    **取值范围**：
    最小值0，最大值2147483647
  report_name
    string    **参数解释**：
    报告名称
    **取值范围**：
    字符长度0-128位
  report_category
    string    **参数解释**：
    报告类别
    **取值范围**：
    字符长度0-64位
  sending_period
    string    **参数解释**：
    报告发送的时间段
    **取值范围**：
    字符长度0-64位
  topic_urn
    string    **参数解释**：
    主题URN
    **取值范围**：
    字符长度0-256位
  display_name
    string    **参数解释**：
    主题的显示名
    **取值范围**：
    字符长度0-256位
  logo_type
    string    **参数解释**：
    报告logo类型
    **取值范围**：
    - default：华为logo
    - customize：自定义logo
  logo_id
    string    **参数解释**：
    自定义logo的文件ID
    **取值范围**：
    字符长度0-256位
  subscription_type
    string    **参数解释**：
    订阅的方式
    **取值范围**：
    字符长度0-64位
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
  overview_info.dashboard_info_list.[N]
    array<object>    安全总览内容
  overview_info.risky_trend_info_list.[N]
    array<object>    风险趋势内容
  overview_info.risky_distribution_info_list.[N]
    array<object>    风险分布内容
  overview_info.top_risky_host_info_list.[N]
    array<object>    top5风险主机信息
  overview_info.top_account_crack_info_list.[N]
    array<object>    top5暴力破解来源信息
  overview_info.host_info_list.[N]
    array<object>    服务器信息
  overview_info.overall_situation_info_list.[N]
    array<object>    总体情况信息
  scans_info.vulnerabilities_statistics_info_list.[N]
    array<object>    漏洞统计信息
  scans_info.account_change_history_info_list.[N]
    array<object>    资产账号变动记录
  scans_info.danger_ports_info_list.[N]
    array<object>    危险开放端口信息
  scans_info.weak_pwd_info_list.[N]
    array<object>    弱口令信息
  intrusion_info.risky_account_info_list.[N]
    array<object>    风险账号信息
  intrusion_info.abnormal_login_info_list.[N]
    array<object>    异地登录信息
  intrusion_info.malicious_program_info_list.[N]
    array<object>    恶意程序信息
  intrusion_info.webshell_info_list.[N]
    array<object>    网站后门信息
  intrusion_info.account_crack_info_list.[N]
    array<object>    账号破解信息
  intrusion_info.critical_file_change_info_list.[N]
    array<object>    关键文件变更信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "display_name": "安全报告",
  "logo_id": "",
  "logo_type": "default",
  "report_category": "weekly",
  "report_id": 1,
  "report_name": "安全报告",
  "report_sub_id": 0,
  "sending_period": "weekly",
  "subscription_type": "email",
  "topic_urn": "urn:smn:cn-north-5:xxx:xxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
