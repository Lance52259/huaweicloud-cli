# ShowProtectStatistics

查询守护天数，病毒库更新时间，漏洞库更新时间，各模块累计次数。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/overview/protection/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
```

## 请求示例

```bash
hcloud HSS ShowProtectStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vul_library_update_time
    integer    **参数解释**:
    漏洞库更新时间
    **取值范围**:
    最小值0，最大值4071095999000
  protect_days
    integer    **参数解释**:
    守护天数
    **取值范围**:
    最小值0，最大值4071095999000
  threat_library_update_time
    integer    **参数解释**:
    病毒库更新时间
    **取值范围**:
    最小值0，最大值4071095999000
  vul_detected_total_num
    integer    **参数解释**:
    漏洞累计已检测数量
    **取值范围**:
    最小值0，最大值4071095999000
  baseline_detected_total_num
    integer    **参数解释**:
    累计检测基线总数量
    **取值范围**:
    最小值0，最大值4071095999000
  finger_scan_total_num
    integer    **参数解释**:
    累计扫描指纹数量
    **取值范围**:
    最小值0，最大值4071095999000
  alarm_detected_total_num
    integer    **参数解释**:
    入侵检测累计检测告警总数量
    **取值范围**:
    最小值0，最大值4071095999000
  ransomware_alarm_detected_total_num
    integer    **参数解释**:
    累计防御勒索病毒告警次数
    **取值范围**:
    最小值0，最大值4071095999000
  file_alarm_detected_total_num
    integer    **参数解释**:
    文件完整性监控累计检测文件变更告警总数
    **取值范围**:
    最小值0，最大值4071095999000
  rasp_alarm_detected_total_num
    integer    **参数解释**:
    应用防护累计检测告警总数
    **取值范围**:
    最小值0，最大值4071095999000
  wtp_alarm_detected_total_num
    integer    **参数解释**:
    网页防篡改累计抵御网页防篡改次数
    **取值范围**:
    最小值0，最大值4071095999000
  image_risk_total_num
    integer    **参数解释**:
    容器镜像安全累计检测风险个数
    **取值范围**:
    最小值0，最大值4071095999000
  container_alarm_total_num
    integer    **参数解释**:
    容器安全防护累计检测容器告警个数
    **取值范围**:
    最小值0，最大值4071095999000
  container_firewall_policy_total_num
    integer    **参数解释**:
    容器防火墙累计设置策略条数
    **取值范围**:
    最小值0，最大值4071095999000
  auto_kill_virus_status
    boolean    **参数解释**:
    是否开启恶意自动查杀
    **取值范围**:
    - true：是。
    - false：否。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_detected_total_num": 663286,
  "auto_kill_virus_status": true,
  "baseline_detected_total_num": 2042297,
  "container_alarm_total_num": 487864,
  "container_firewall_policy_total_num": 18,
  "file_alarm_detected_total_num": 749,
  "finger_scan_total_num": 1097850,
  "image_risk_total_num": 751368,
  "protect_days": 1947,
  "ransomware_alarm_detected_total_num": 0,
  "rasp_alarm_detected_total_num": 54268,
  "threat_library_update_time": 1740708601000,
  "vul_detected_total_num": 112734,
  "vul_library_update_time": 1757468250000,
  "wtp_alarm_detected_total_num": 130876
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
