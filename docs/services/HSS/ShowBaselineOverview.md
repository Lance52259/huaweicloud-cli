# ShowBaselineOverview

查询基线检查的统计数据信息，用来展示基线检查页面的统计数据和图表数据，包括最近检测时间、检测主机数、检测基线数、主机配置检查项数、主机配置基线通过率、主机配置风险top5、主机弱口令检测统计、主机弱口令风险top5等。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/overview`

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
  --group_id
    optional    string    query    **参数解释**:
    策略组ID。当传此字段时，返回当前策略组ID下的数据。当不传此字段时，返回当前企业项目下所有数据。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --statistics_type
    optional    string    query    **参数解释**
    统计类型，不同的查询类型返回不同的统计数据，为空表示返回所有数据
    **约束限制**
    不涉及
    **取值范围**
    - weakpwd: 查询主机弱口令检测统计数据
    - baseline_passrate: 查询基线检查通过率、主机配置基线通过率、基线风险统计、未通过检查项/已检查项
    - host_risk_top_5: 查询主机配置风险TO5
    - host_num: 未通过主机/主机总数
    
    **默认取值**
    不涉及
```

## 请求示例

```bash
hcloud HSS ShowBaselineOverview --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scan_time
    integer    **参数解释**:
    最新检测时间(ms)。
    **取值范围**:
    取值0-9223372036854775807
  host_num
    integer    **参数解释**:
    检查服务器数量。
    **取值范围**:
    取值0-2147483647
  failed_host_num
    integer    **参数解释**:
    未通过主机数。
    **取值范围**:
    取值0-2147483647
  check_type_num
    integer    **参数解释**:
    检测基线数量。例如共检测了SSH、CentOS 7这2个配置检测（基线）类型，值就是2。
    **取值范围**:
    取值0-2147483647
  check_rule_num
    integer    **参数解释**:
    基线检测项（检测规则）数量。例如SSH基线检测了17条规则，CentOS 7基线检测了60条规则，值就是17+60=77。
    **取值范围**:
    取值0-2147483647
  check_rule_pass_rate
    integer    **参数解释**:
    基线检查项通过率。
    **取值范围**:
    取值0-2147483647
  cn_standard_check_rule_pass_rate
    integer    **参数解释**:
    云安全实践基线检查项通过率。
    **取值范围**:
    取值0-2147483647
  hw_standard_check_rule_pass_rate
    integer    **参数解释**:
    等保合规基线检查项通过率。
    **取值范围**:
    取值0-2147483647
  check_rule_failed_num
    integer    **参数解释**:
    未通过的检查项数量。
    **取值范围**:
    取值0-2147483647
  check_rule_high_risk
    integer    **参数解释**:
    高危检查项数量。
    **取值范围**:
    取值0-2147483647
  check_rule_medium_risk
    integer    **参数解释**:
    中危检查项数量。
    **取值范围**:
    取值0-2147483647
  check_rule_low_risk
    integer    **参数解释**:
    低危检查项数量。
    **取值范围**:
    取值0-2147483647
  weak_pwd_total_host
    integer    **参数解释**:
    弱口令检测主机总数。
    **取值范围**:
    取值0-2147483647
  weak_pwd_risk
    integer    **参数解释**:
    弱口令检测结果：有弱口令的主机数。
    **取值范围**:
    取值0-2147483647
  weak_pwd_normal
    integer    **参数解释**:
    弱口令检测结果：无弱口令的主机数。
    **取值范围**:
    取值0-2147483647
  weak_pwd_not_protected
    integer    **参数解释**:
    弱口令检测结果：未开启防护的主机数。
    **取值范围**:
    取值0-2147483647
  host_risks.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  host_risks.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  host_risks.[N].host_ip
    string    **参数解释**:
    服务器IP
    **取值范围**:
    字符长度1-128位
  host_risks.[N].scan_time
    integer    **参数解释**:
    扫描时间(ms)。
    **取值范围**:
    取值0-9223372036854775807
  host_risks.[N].high_risk_num
    integer    **参数解释**:
    高危风险数量。
    **取值范围**:
    取值0-2147483647
  host_risks.[N].medium_risk_num
    integer    **参数解释**:
    中危风险数量。
    **取值范围**:
    取值0-2147483647
  host_risks.[N].low_risk_num
    integer    **参数解释**:
    低危风险数量。
    **取值范围**:
    取值0-2147483647
  weak_pwd_risk_hosts.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  weak_pwd_risk_hosts.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  weak_pwd_risk_hosts.[N].host_ip
    string    **参数解释**:
    服务器IP
    **取值范围**:
    字符长度1-128位
  weak_pwd_risk_hosts.[N].weak_pwd_num
    integer    **参数解释**:
    弱口令数量。
    **取值范围**:
    取值0-2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_rule_failed_num": 100,
  "check_rule_high_risk": 100,
  "check_rule_low_risk": 100,
  "check_rule_medium_risk": 100,
  "check_rule_num": 100,
  "check_rule_pass_rate": 100,
  "check_type_num": 100,
  "cn_standard_check_rule_pass_rate": 100,
  "failed_host_num": 99,
  "host_num": 100,
  "host_risks": [
    {
      "high_risk_num": 100,
      "host_id": "00bd5209-d8df-43af-bf91-5c0cfc965a1b",
      "host_ip": "192.168.1.1",
      "host_name": "name",
      "low_risk_num": 0,
      "medium_risk_num": 100,
      "scan_time": 1760607432824
    }
  ],
  "hw_standard_check_rule_pass_rate": 100,
  "scan_time": 1760607432824,
  "weak_pwd_normal": 100,
  "weak_pwd_not_protected": 100,
  "weak_pwd_risk": 100,
  "weak_pwd_risk_hosts": [
    {
      "host_id": "00bd5209-d8df-43af-bf91-5c0cfc965a1b",
      "host_ip": "192.168.1.1",
      "host_name": "name",
      "weak_pwd_num": 100
    }
  ],
  "weak_pwd_total_host": 100
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
