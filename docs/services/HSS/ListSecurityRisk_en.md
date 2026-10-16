# ListSecurityRisk

This API is used to query the security risk list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/overview/security/risk/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ListSecurityRisk --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  alarm_risk.risk_list.[N].severity
    string    **Definition**
    Risk level.
    **Range**
    Length: 0 to 32 characters
  alarm_risk.risk_list.[N].risk_num
    integer    **Definition**
    Number of risks.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  alarm_risk.risk_list.[N].effected_host_num
    integer    **Definition**
    Number of affected assets.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  alarm_risk.deduct_score
    number    **Definition**
    Score deduction
    **Range**
    Minimum value: 0; maximum value: 30
  alarm_risk.policy_list.[N].policy_id
    string    Policy ID
  alarm_risk.policy_list.[N].policy_name
    string    Policy name
  alarm_risk.policy_list.[N].os_type
    string    OS type
  alarm_risk.policy_list.[N].host_num
    integer    Associated servers
  alarm_risk.policy_list.[N].rule_name
    string    Detection feature rule name, which is separated by commas (,).
  alarm_risk.total_risk_num
    integer    **Definition**
    Total number of risks.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  baseline_risk.risk_list.[N].severity
    string    **Definition**
    Risk level.
    **Range**
    Length: 0 to 32 characters
  baseline_risk.risk_list.[N].risk_num
    integer    **Definition**
    Number of risks.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  baseline_risk.risk_list.[N].effected_host_num
    integer    **Definition**
    Number of affected assets.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  baseline_risk.deduct_score
    number    **Definition**
    Score deduction
    **Range**
    Minimum value: 0; maximum value: 20
  baseline_risk.policy_list.[N].policy_id
    string    Policy ID
  baseline_risk.policy_list.[N].policy_name
    string    Policy name
  baseline_risk.policy_list.[N].os_type
    string    OS type
  baseline_risk.policy_list.[N].host_num
    integer    Associated servers
  baseline_risk.policy_list.[N].rule_name
    string    Detection feature rule name, which is separated by commas (,).
  baseline_risk.existed_pwd_host_num
    integer    **Definition**
    Number of servers with weak passwords.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  baseline_risk.un_scanned_baseline_host_num
    integer    **Definition**
    Number of servers where baseline check is not performed.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  baseline_risk.total_risk_num
    integer    **Definition**
    Total number of risks.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  asset_risk.existed_danger_port_host_num
    integer    **Definition**
    Number of servers with dangerous ports.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  asset_risk.policy_list.[N].policy_id
    string    Policy ID
  asset_risk.policy_list.[N].policy_name
    string    Policy name
  asset_risk.policy_list.[N].os_type
    string    OS type
  asset_risk.policy_list.[N].host_num
    integer    Associated servers
  asset_risk.policy_list.[N].rule_name
    string    Detection feature rule name, which is separated by commas (,).
  asset_risk.deduct_score
    number    **Definition**
    Score deduction
    **Range**
    Minimum value: 0; maximum value: 10
  asset_risk.total_risk_num
    integer    **Definition**
    Total number of risks.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  security_protect_risk.un_open_protection_host_num
    integer    **Definition**
    Number of unprotected servers.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  security_protect_risk.deduct_score
    number    **Definition**
    Score deduction
    **Range**
    Minimum value: 0; maximum value: 10
  security_protect_risk.total_risk_num
    integer    **Definition**
    Total number of risks.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  vul_risk.risk_list.[N].severity
    string    **Definition**
    Risk level.
    **Range**
    Length: 0 to 32 characters
  vul_risk.risk_list.[N].risk_num
    integer    **Definition**
    Number of risks.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  vul_risk.risk_list.[N].effected_host_num
    integer    **Definition**
    Number of affected assets.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  vul_risk.deduct_score
    number    **Definition**
    Score deduction
    **Range**
    Minimum value: 0; maximum value: 20
  vul_risk.un_scanned_host_num
    integer    **Definition**
    Number of servers where vulnerability scan is not performed (in the past month)
    **Range**
    Minimum value: 0; maximum value: 2147483647
  vul_risk.total_risk_num
    integer    **Definition**
    Total number of risks.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  image_risk.deduct_score
    number    **Definition**
    Score deduction
    **Range**
    Minimum value: 0; maximum value: 10
  image_risk.un_scanned_image_num
    integer    **Definition**
    Number of unscanned images.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  image_risk.risk_list.[N].severity
    string    **Definition**
    Risk level.
    **Range**
    Length: 0 to 32 characters
  image_risk.risk_list.[N].image_num
    integer    **Definition**
    Number of images
    **Range**
    Minimum value: 0; maximum value: 2147483647
  image_risk.total_risk_num
    integer    **Definition**
    Total number of risks.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  total_risk_num
    integer    **Definition**
    Total number of risks
    **Range**
    Minimum value: 0; maximum value: 2147483647
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
