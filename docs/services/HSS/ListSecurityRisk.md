# ListSecurityRisk

查询安全风险列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/overview/security/risk/list`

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
hcloud HSS ListSecurityRisk --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_risk.risk_list.[N].severity
    string    **参数解释**：
    风险级别
    **取值范围**:
    字符长度0-32位
  alarm_risk.risk_list.[N].risk_num
    integer    **参数解释**：
    风险数量
    **取值范围**:
    最小值0，最大值2147483647
  alarm_risk.risk_list.[N].effected_host_num
    integer    **参数解释**：
    受影响资产数量
    **取值范围**:
    最小值0，最大值2147483647
  alarm_risk.deduct_score
    number    **参数解释**：
    扣分
    **取值范围**:
    最小值0，最大值30
  alarm_risk.policy_list.[N].policy_id
    string    策略ID
  alarm_risk.policy_list.[N].policy_name
    string    策略名称
  alarm_risk.policy_list.[N].os_type
    string    操作系统类型
  alarm_risk.policy_list.[N].host_num
    integer    关联服务器数
  alarm_risk.policy_list.[N].rule_name
    string    检测特性规则名称，中间以逗号隔开
  alarm_risk.total_risk_num
    integer    **参数解释**：
    风险总数
    **取值范围**:
    最小值0，最大值2147483647
  baseline_risk.risk_list.[N].severity
    string    **参数解释**：
    风险级别
    **取值范围**:
    字符长度0-32位
  baseline_risk.risk_list.[N].risk_num
    integer    **参数解释**：
    风险数量
    **取值范围**:
    最小值0，最大值2147483647
  baseline_risk.risk_list.[N].effected_host_num
    integer    **参数解释**：
    受影响资产数量
    **取值范围**:
    最小值0，最大值2147483647
  baseline_risk.deduct_score
    number    **参数解释**：
    扣分
    **取值范围**:
    最小值0，最大值20
  baseline_risk.policy_list.[N].policy_id
    string    策略ID
  baseline_risk.policy_list.[N].policy_name
    string    策略名称
  baseline_risk.policy_list.[N].os_type
    string    操作系统类型
  baseline_risk.policy_list.[N].host_num
    integer    关联服务器数
  baseline_risk.policy_list.[N].rule_name
    string    检测特性规则名称，中间以逗号隔开
  baseline_risk.existed_pwd_host_num
    integer    **参数解释**：
    存在弱口令主机数量
    **取值范围**:
    最小值0，最大值2147483647
  baseline_risk.un_scanned_baseline_host_num
    integer    **参数解释**：
    未进行基线配置检查的主机数
    **取值范围**:
    最小值0，最大值2147483647
  baseline_risk.total_risk_num
    integer    **参数解释**：
    风险总数
    **取值范围**:
    最小值0，最大值2147483647
  asset_risk.existed_danger_port_host_num
    integer    **参数解释**：
    存在危险端口主机数
    **取值范围**:
    最小值0，最大值2147483647
  asset_risk.policy_list.[N].policy_id
    string    策略ID
  asset_risk.policy_list.[N].policy_name
    string    策略名称
  asset_risk.policy_list.[N].os_type
    string    操作系统类型
  asset_risk.policy_list.[N].host_num
    integer    关联服务器数
  asset_risk.policy_list.[N].rule_name
    string    检测特性规则名称，中间以逗号隔开
  asset_risk.deduct_score
    number    **参数解释**：
    扣分
    **取值范围**:
    最小值0，最大值10
  asset_risk.total_risk_num
    integer    **参数解释**：
    风险总数
    **取值范围**:
    最小值0，最大值2147483647
  security_protect_risk.un_open_protection_host_num
    integer    **参数解释**：
    未开主机安全防护主机数
    **取值范围**:
    最小值0，最大值2147483647
  security_protect_risk.deduct_score
    number    **参数解释**：
    扣分
    **取值范围**:
    最小值0，最大值10
  security_protect_risk.total_risk_num
    integer    **参数解释**：
    风险总数
    **取值范围**:
    最小值0，最大值2147483647
  vul_risk.risk_list.[N].severity
    string    **参数解释**：
    风险级别
    **取值范围**:
    字符长度0-32位
  vul_risk.risk_list.[N].risk_num
    integer    **参数解释**：
    风险数量
    **取值范围**:
    最小值0，最大值2147483647
  vul_risk.risk_list.[N].effected_host_num
    integer    **参数解释**：
    受影响资产数量
    **取值范围**:
    最小值0，最大值2147483647
  vul_risk.deduct_score
    number    **参数解释**：
    扣分
    **取值范围**:
    最小值0，最大值20
  vul_risk.un_scanned_host_num
    integer    **参数解释**：
    未进行漏洞扫描主机数(一个月内)
    **取值范围**:
    最小值0，最大值2147483647
  vul_risk.total_risk_num
    integer    **参数解释**：
    风险总数
    **取值范围**:
    最小值0，最大值2147483647
  image_risk.deduct_score
    number    **参数解释**：
    扣分
    **取值范围**:
    最小值0，最大值10
  image_risk.un_scanned_image_num
    integer    **参数解释**：
    未扫描镜像数
    **取值范围**:
    最小值0，最大值2147483647
  image_risk.risk_list.[N].severity
    string    **参数解释**：
    风险级别
    **取值范围**:
    字符长度0-32位
  image_risk.risk_list.[N].image_num
    integer    **参数解释**：
    镜像数量
    **取值范围**:
    最小值0，最大值2147483647
  image_risk.total_risk_num
    integer    **参数解释**：
    风险总数
    **取值范围**:
    最小值0，最大值2147483647
  total_risk_num
    integer    **参数解释**：
    总风险数量
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_risk": {
    "deduct_score": 30,
    "policy_list": [
      {
        "host_num": 1,
        "os_type": "xxx",
        "policy_id": "xxx",
        "policy_name": "xxx",
        "rule_name": "xxx"
      }
    ],
    "risk_list": [
      {
        "effected_host_num": 35,
        "risk_num": 27,
        "severity": "Critical"
      },
      {
        "effected_host_num": 35,
        "risk_num": 4103,
        "severity": "High"
      },
      {
        "effected_host_num": 35,
        "risk_num": 75,
        "severity": "Medium"
      },
      {
        "effected_host_num": 35,
        "risk_num": 936,
        "severity": "Low"
      }
    ],
    "total_risk_num": 5145
  },
  "asset_risk": {
    "deduct_score": 0,
    "existed_danger_port_host_num": 0,
    "policy_list": [
      {
        "host_num": 1,
        "os_type": "xxxx",
        "policy_id": "xxxx",
        "policy_name": "xxxx",
        "rule_name": "xxxx"
      }
    ],
    "total_risk_num": 0
  },
  "baseline_risk": {
    "deduct_score": 20,
    "existed_pwd_host_num": 16,
    "policy_list": [
      {
        "host_num": 1,
        "os_type": "xxx",
        "policy_id": "xxx",
        "policy_name": "xxx",
        "rule_name": "xxx"
      }
    ],
    "risk_list": [
      {
        "effected_host_num": 1,
        "risk_num": 1,
        "severity": "High"
      },
      {
        "effected_host_num": 1,
        "risk_num": 1,
        "severity": "Low"
      },
      {
        "effected_host_num": 11,
        "risk_num": 18,
        "severity": "Medium"
      }
    ],
    "total_risk_num": 39,
    "un_scanned_baseline_host_num": 3
  },
  "image_risk": {
    "deduct_score": 10,
    "risk_list": [
      {
        "image_num": 507,
        "severity": "High"
      },
      {
        "image_num": 120,
        "severity": "Medium"
      },
      {
        "image_num": 0,
        "severity": "Low"
      }
    ],
    "total_risk_num": 632,
    "un_scanned_image_num": 5
  },
  "security_protect_risk": {
    "deduct_score": 10,
    "total_risk_num": 118,
    "un_open_protection_host_num": 118
  },
  "total_risk_num": 10663,
  "vul_risk": {
    "deduct_score": 20,
    "risk_list": [
      {
        "effected_host_num": 34,
        "risk_num": 500,
        "severity": "High"
      },
      {
        "effected_host_num": 36,
        "risk_num": 3569,
        "severity": "Medium"
      },
      {
        "effected_host_num": 35,
        "risk_num": 658,
        "severity": "Low"
      }
    ],
    "total_risk_num": 4729,
    "un_scanned_host_num": 2
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
