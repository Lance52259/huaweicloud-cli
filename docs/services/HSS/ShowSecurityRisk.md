# ShowSecurityRisk

查询项目安全风险信息，包含主机风险（告警、漏洞、基线、可疑进程）和容器风险（漏洞），以及7天安全风险趋势数据

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/overview/security/risk`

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
```

## 请求示例

```bash
hcloud HSS ShowSecurityRisk --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  host_risk_info.baseline_risk_num
    integer    **参数解释**:
    基线风险数量
    **取值范围**:
    最小值0，最大值2147483647
  host_risk_info.vul_total_num
    integer    **参数解释**:
    漏洞总数
    **取值范围**:
    最小值0，最大值2147483647
  host_risk_info.critical_vul_num
    integer    **参数解释**:
    紧急漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  host_risk_info.alarm_total_num
    integer    **参数解释**:
    告警总数
    **取值范围**:
    最小值0，最大值2147483647
  host_risk_info.critical_alarm_num
    integer    **参数解释**:
    需紧急处理的告警（危急+高危）
    **取值范围**:
    最小值0，最大值2147483647
  host_risk_info.unhandled_suspicious_process_num
    integer    **参数解释**:
    待处理可疑进程数量
    **取值范围**:
    最小值0，最大值2147483647
  container_risk_info.baseline_risk_num
    integer    **参数解释**:
    基线风险数量
    **取值范围**:
    最小值0，最大值2147483647
  container_risk_info.vul_total_num
    integer    **参数解释**:
    漏洞总数
    **取值范围**:
    最小值0，最大值2147483647
  container_risk_info.critical_vul_num
    integer    **参数解释**:
    紧急漏洞数量
    **取值范围**:
    最小值0，最大值2147483647
  trend_data_list.[N].baseline_risk_num
    integer    **参数解释**:
    基线风险数量
    **取值范围**:
    最小值0，最大值2147483647
  trend_data_list.[N].asset_risk_num
    integer    **参数解释**:
    资产风险数量
    **取值范围**:
    最小值0，最大值2147483647
  trend_data_list.[N].alarm_risk_num
    integer    **参数解释**:
    告警数量
    **取值范围**:
    最小值0，最大值2147483647
  trend_data_list.[N].vul_risk_num
    integer    **参数解释**:
    漏洞数
    **取值范围**:
    最小值0，最大值2147483647
  trend_data_list.[N].update_time
    integer    **参数解释**：
    创建时间
    **取值范围**：
    最小值0，最大值9223372036854775807
  trend_data_list.[N].time
    integer    **参数解释**:
    时间，毫秒级时间戳
    **取值范围**:
    最小值0，最大值9223372036854775807
  trend_data_list.[N].score
    number    **参数解释**:
    分数
    **取值范围**:
    最小值0，最大值100
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "container_risk_info": {
    "baseline_risk_num": 2,
    "critical_vul_num": 1,
    "vul_total_num": 8
  },
  "host_risk_info": {
    "alarm_total_num": 10,
    "baseline_risk_num": 5,
    "critical_alarm_num": 2,
    "critical_vul_num": 3,
    "unhandled_suspicious_process_num": 1,
    "vul_total_num": 20
  },
  "trend_data_list": [
    {
      "alarm_risk_num": 10,
      "asset_risk_num": 3,
      "baseline_risk_num": 5,
      "score": 85.5,
      "time": 1615478400000,
      "update_time": 1615564800000,
      "vul_risk_num": 20
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
