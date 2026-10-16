# ShowVulReportData

在主机视图中导出漏洞报告详细报告pdf格式。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/vulnerability/report/data`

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
  --handle_status
    required    string    body    **参数解释**:
    处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    - unhandled：未处理。
    - handled：已处理。
    
    **默认取值**:
    不涉及
  --asset_value
    optional    string    body    **参数解释**:
    资产重要性
    **约束限制**:
    不涉及
    **取值范围**:
    - important：重要资产。
    - common：一般资产。
    - test：测试资产。
    
    **默认取值**:
    不涉及
  --group_name
    optional    string    body    **参数解释**：
    服务器组名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-64位
    **默认取值**：
    不涉及
  --host_ids.[N]
    optional    array<string>    body    **参数解释**：
    主机ID
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
  --host_ip
    optional    string    body    **参数解释**：
    主机ip
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-128位
    **默认取值**：
    不涉及
  --host_name
    optional    string    body    **参数解释**：
    主机名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-64位
    **默认取值**：
    不涉及
  --severity_level
    optional    string    body    **参数解释**:
    漏洞风险等级
    **约束限制**:
    不涉及
    **取值范围**:
    - High：高。
    - Medium：中等。
    - Low：低。
    - Security：安全。
    
    **默认取值**:
    不涉及
  --status
    optional    string    body    **参数解释**:
    主机的漏洞状态
    **约束限制**:
    不涉及
    **取值范围**:
    - vul_status_unfix：未处理。
    - vul_status_ignored：已忽略。
    - vul_status_verified：验证中。
    - vul_status_fixing：修复中。
    - vul_status_fixed：已修复。
    - vul_status_reboot：修复待重启。
    - vul_status_failed：修复失败。
    - vul_status_fix_after_reboot：请重启主机再次修复。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ShowVulReportData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowVulReportData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_value": "value",
    "group_name": "value",
    "handle_status": "value",
    "host_ids": [
      {}
    ],
    "host_ip": "value",
    "host_name": "value",
    "severity_level": "value",
    "status": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS ShowVulReportData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sumary.vul_num_repair_necessity
    integer    **参数解释**:
    紧急修复漏洞数量
    **取值范围**:
    最小值0，最大值1000000
  summary.vul_num_repair_necessity
    integer    **参数解释**:
    紧急修复漏洞数量
    **取值范围**:
    最小值0，最大值1000000
  summary.vul_num_unfixed
    integer    **参数解释**:
    未完成修复的漏洞数量
    **取值范围**:
    最小值0，最大值1000000
  summary.vul_num_linux
    integer    **参数解释**:
    linux漏洞数量
    **取值范围**:
    最小值0，最大值1000000
  summary.vul_num_windows
    integer    **参数解释**:
    windows的漏洞数量
    **取值范围**:
    最小值0，最大值1000000
  summary.vul_num_web_cms
    integer    **参数解释**:
    web-cms的漏洞数量
    **取值范围**:
    最小值0，最大值1000000
  summary.vul_num_app
    integer    **参数解释**:
    应用漏洞
    **取值范围**:
    最小值0，最大值1000000
  summary.host_num_risk
    integer    **参数解释**:
    有风险的主机数量
    **取值范围**:
    最小值0，最大值1000000
  summary.host_num_high_risk
    integer    **参数解释**:
    有高危风险的主机数量
    **取值范围**:
    最小值0，最大值1000000
  summary.host_num_medium_risk
    integer    **参数解释**:
    有中危风险的主机数量
    **取值范围**:
    最小值0，最大值1000000
  summary.host_num_low_risk
    integer    **参数解释**:
    有低危风险的主机数量
    **取值范围**:
    最小值0，最大值1000000
  summary.affect_asset_num_important
    integer    **参数解释**:
    受影响的重要资产数量
    **取值范围**:
    最小值0，最大值1000000
  summary.affect_asset_num_common
    integer    **参数解释**:
    受影响的一般资产数量
    **取值范围**:
    最小值0，最大值1000000
  summary.affect_asset_num_test
    integer    **参数解释**:
    受影响的测试资产数量
    **取值范围**:
    最小值0，最大值1000000
  hosts.[N].host_name
    string    **参数解释**：
    主机名称
    **取值范围**：
    字符长度1-256位
  hosts.[N].public_ip
    string    **参数解释**：
    服务器公网ip
    **取值范围**：
    字符长度1-64位
  hosts.[N].private_ip
    string    **参数解释**：
    服务器私网ip
    **取值范围**：
    字符长度0-128位
  hosts.[N].scan_time
    integer    **参数解释**：
    最近扫描时间
    **取值范围**：
    最小值0，最大值9223372036854775807
  hosts.[N].severity_level
    string    **参数解释**：
    漏洞风险等级
    **取值范围**：
    - Critical：紧急。
    - High：高危。
    - Medium：中危。
    - Low：低危。
  hosts.[N].vul_total_num
    integer    **参数解释**：
    漏洞数
    **取值范围**：
    最小值0，最大值10000000
  hosts.[N].host_id
    string    **参数解释**：
    主机ID
    **取值范围**：
    字符长度1-128位
  vulnerabilities.[N].vul_name
    string    **参数解释**：
    漏洞名称
    **取值范围**：
    字符长度0-256位
  vulnerabilities.[N].scan_time
    integer    **参数解释**：
    最近扫描时间
    **取值范围**：
    最小值0，最大值9223372036854775807
  vulnerabilities.[N].type
    string    **参数解释**：
    漏洞类型
    **取值范围**：
    - linux_vul：linux漏洞。
    - windows_vul：windows漏洞。
    - web_cms：Web-CMS漏洞。
    - app_vul：应用漏洞。
  vulnerabilities.[N].cve_list.[N].cve_id
    string    **参数解释**：
    CVE ID
    **取值范围**：
    字符长度1-32位
  vulnerabilities.[N].cve_list.[N].cvss
    number    **参数解释**：
    CVSS分值
    **取值范围**：
    最小值0，最大值10
  vulnerabilities.[N].repair_priority
    string    **参数解释**：
    修复优先级
    **取值范围**：
    - Critical：紧急。
    - High：高。
    - Medium：中。
    - Low：低。
  vulnerabilities.[N].host_num
    integer    **参数解释**：
    影响主机数量
    **取值范围**：
    最小值0，最大值20000
  vulnerabilities.[N].host_id_list.[N]
    array<string>    **参数解释**：
    主机ID
    **取值范围**：
    字符长度1-128位
  report_create_time
    integer    **参数解释**：
    报告生成时间
    **取值范围**：
    最小值0，最大值9223372036854775807
  vulnerability_total_count
    integer    **参数解释**：
    漏洞总数量
    **取值范围**：
    最小值0，最大值10000000
  host_total_count
    integer    **参数解释**：
    主机总数量
    **取值范围**：
    最小值0，最大值20000
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "host_total_count": 23,
  "hosts": [
    {
      "host_id": "cf2f2f7d-48be-45a0-ad6f-5a89e62c4677",
      "host_name": "00693117",
      "private_ip": "192.168.0.246",
      "public_ip": "192.168.0.246",
      "scan_time": 253,
      "severity_level": "High",
      "vul_total_num": 1
    }
  ],
  "report_create_time": 1755570076030,
  "summary": {
    "affect_asset_num_common": 0,
    "affect_asset_num_important": 1,
    "affect_asset_num_test": 0,
    "host_num_high_risk": 1,
    "host_num_low_risk": 1,
    "host_num_medium_risk": 1,
    "host_num_risk": 1,
    "vul_num_app": 1,
    "vul_num_linux": 1,
    "vul_num_repair_necessity": 0,
    "vul_num_unfixed": 1,
    "vul_num_web_cms": 0,
    "vul_num_windows": 0
  },
  "vulnerabilities": [
    {
      "cve_list": [
        {
          "cve_id": "CVE-2024-50602",
          "cvss": 5
        }
      ],
      "host_id_list": [
        "cf2f2f7d-48be-45a0-ad6f-5a89e62c4677"
      ],
      "host_num": 1,
      "repair_priority": "High",
      "scan_time": 1755139626431,
      "type": "linux_vul",
      "vul_name": "HCE2-SA-2025-0089 An update for expat is now available for HCE 2.0"
    }
  ],
  "vulnerability_total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
