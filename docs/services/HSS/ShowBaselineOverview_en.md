# ShowBaselineOverview

This API is used to query statistics for baseline checks and display statistics and chart data on the baseline check page, including last scan time, number of checked servers, number of checked baseline items, number of checked server configuration items, pass rate of server configuration baselines, top 5 host configuration risks, weak password detection statistics, and top 5 weak password risks.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/overview`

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
  --group_id
    optional    string    query    **Definition**
    Policy group ID. If this field is specified, data of the current policy group ID is returned. If this field is not specified, all data of the current enterprise project is returned.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --statistics_type
    optional    string    query    **Definition**
    Statistical type. Different query types return different statistics. If this parameter is left empty, all data is returned.
    **Constraints**
    N/A
    **Range**
    - **weakpwd**: Query the statistics of servers with weak passwords.
    - **baseline_passrate**: Query the baseline check pass rate, server configuration baseline pass rate, baseline risk statistics, and failed/total check items.
    - **host_risk_top_5**: Query the top 5 servers with unsafe settings.
    - **host_num**: Unsafe/Total Servers
    
    **Default Value**
    N/A
```

## Examples

```bash
hcloud HSS ShowBaselineOverview --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  scan_time
    integer    **Definition**
    Latest check time (ms).
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  host_num
    integer    **Definition**
    Check the number of servers.
    **Range**
    The value range is 0 to 2,147,483,647.
  failed_host_num
    integer    **Definition**
    Number of unsafe servers.
    **Range**
    The value range is 0 to 2,147,483,647.
  check_type_num
    integer    **Definition**
    Number of checked baselines. For example, if SSH and CentOS 7 are checked, the value is 2.
    **Range**
    The value range is 0 to 2,147,483,647.
  check_rule_num
    integer    **Definition**
    Number of baseline check items (rules). For example, if 17 rules are checked in the SSH baseline and 60 rules are checked in the CentOS 7 baseline, the value is 77 (17+60).
    **Range**
    The value range is 0 to 2,147,483,647.
  check_rule_pass_rate
    integer    **Definition**
    Baseline inspection pass rate.
    **Range**
    The value range is 0 to 2,147,483,647.
  cn_standard_check_rule_pass_rate
    integer    **Definition**
    Pass rate of cloud security practice baseline check items.
    **Range**
    The value range is 0 to 2,147,483,647.
  hw_standard_check_rule_pass_rate
    integer    **Definition**
    Pass rate of DJCP MLPS baseline check items.
    **Range**
    The value range is 0 to 2,147,483,647.
  check_rule_failed_num
    integer    **Definition**
    Number of failed check items
    **Range**
    The value range is 0 to 2,147,483,647.
  check_rule_high_risk
    integer    **Definition**
    Number of high-risk check items.
    **Range**
    The value range is 0 to 2,147,483,647.
  check_rule_medium_risk
    integer    **Definition**
    Number of medium-risk check items.
    **Range**
    The value range is 0 to 2,147,483,647.
  check_rule_low_risk
    integer    **Definition**
    Number of low-risk check items
    **Range**
    The value range is 0 to 2,147,483,647.
  weak_pwd_total_host
    integer    **Definition**
    Total number of servers where weak password check is performed.
    **Range**
    The value range is 0 to 2,147,483,647.
  weak_pwd_risk
    integer    **Definition**
    Number of servers where weak passwords are detected.
    **Range**
    The value range is 0 to 2,147,483,647.
  weak_pwd_normal
    integer    **Definition**
    Number of servers where no weak passwords are detected.
    **Range**
    The value range is 0 to 2,147,483,647.
  weak_pwd_not_protected
    integer    **Definition**
    Number of servers where no protection is enabled.
    **Range**
    The value range is 0 to 2,147,483,647.
  host_risks.[N].host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  host_risks.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  host_risks.[N].host_ip
    string    **Definition**
    Server IP Address
    **Range**
    The value can contain 1 to 128 characters.
  host_risks.[N].scan_time
    integer    **Definition**
    Scan time (ms).
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  host_risks.[N].high_risk_num
    integer    **Definition**
    Number of high risks.
    **Range**
    The value range is 0 to 2,147,483,647.
  host_risks.[N].medium_risk_num
    integer    **Definition**
    Number of medium risks.
    **Range**
    The value range is 0 to 2,147,483,647.
  host_risks.[N].low_risk_num
    integer    **Definition**
    Number of low risks.
    **Range**
    The value range is 0 to 2,147,483,647.
  weak_pwd_risk_hosts.[N].host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  weak_pwd_risk_hosts.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  weak_pwd_risk_hosts.[N].host_ip
    string    **Definition**
    Server IP Address
    **Range**
    The value can contain 1 to 128 characters.
  weak_pwd_risk_hosts.[N].weak_pwd_num
    integer    **Definition**
    Number of weak passwords.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
