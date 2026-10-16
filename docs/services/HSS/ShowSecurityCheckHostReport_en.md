# ShowSecurityCheckHostReport

This API is used to query the security check report of a specified server.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/security-check/host-report/{{host_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    Server ID
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --scan_time
    required    integer    query    **Definition**
    Security check time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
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
hcloud HSS ShowSecurityCheckHostReport --cli-profile=profileName --project_id=value --host_id=value --scan_time=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  host_result.host_info.host_name
    string    **Definition**
    Server name.
    **Range**
    N/A
  host_result.host_info.host_id
    string    **Definition**
    Server ID.
    **Range**
    N/A
  host_result.host_info.private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    N/A
  host_result.host_info.public_ip
    string    **Definition**
    OS
    **Range**
    N/A
  host_result.host_info.os_type
    string    **Definition**
    Server EIP.
    **Range**
    N/A
  host_result.severity
    string    **Definition**
    Risk level.
    **Range**
    - **high**
    - **medium**
    - **low**
    - **safe**
  host_result.risk_rating
    integer    **Definition**
    Security score.
    **Range**
    N/A
  host_result.risk_num
    integer    **Definition**
    Number of risks.
    **Range**
    N/A
  host_result.scan_time
    integer    **Definition**
    Last scan time.
    **Range**
    N/A
  host_status
    string    **Definition**
    Server Health Status
    **Range**
    - **ACTIVE**: running
    - **SHUTOFF**: shut down
    - **BUILDING**: creating
    - **ERROR**: faulty
  scan_period_start
    integer    **Definition**
    Start time of the health check period.
    **Range**
    N/A
  scan_period_end
    integer    **Definition**
    End time of the health check period.
    **Range**
    N/A
  risk_rating
    integer    **Definition**
    Security score
    **Range**
    N/A
  severity
    string    **Definition**
    Risk level.
    **Range**
    - **high**
    - **medium**
    - **low**
    - **safe**
  risk_num
    integer    **Definition**
    Number of security risks.
    **Range**
    N/A
  scan_time
    integer    **Definition**
    Last scan time.
    **Range**
    N/A
  free
    boolean    **Definition**
    Whether the report is a free security check report.
    **Range**
    - true: free security check report
    - false: The security check report is not free of charge.
  event_num_info.total_risk_num
    integer    **Definition**
    Total number of risks.
    **Range**
    N/A
  event_num_info.compare_status
    string    **Definition**
    Comparison with the previous period.
    **Range**
    - lower: decrease
    - increase: increase
    - equals: equal
  event_num_info.compare_num
    integer    **Definition**
    Absolute value of the difference between the current period and the previous period
    **Range**
    N/A
  event_num_info.high_risk_num
    integer    **Definition**
    Number of high risks.
    **Range**
    N/A
  vul_num_info.total_risk_num
    integer    **Definition**
    Total number of risks.
    **Range**
    N/A
  vul_num_info.compare_status
    string    **Definition**
    Comparison with the previous period.
    **Range**
    - lower: decrease
    - increase: increase
    - equals: equal
  vul_num_info.compare_num
    integer    **Definition**
    Absolute value of the difference between the current period and the previous period
    **Range**
    N/A
  vul_num_info.high_risk_num
    integer    **Definition**
    Number of high risks.
    **Range**
    N/A
  baseline_num_info.total_risk_num
    integer    **Definition**
    Total number of risks.
    **Range**
    N/A
  baseline_num_info.compare_status
    string    **Definition**
    Comparison with the previous period.
    **Range**
    - lower: decrease
    - increase: increase
    - equals: equal
  baseline_num_info.compare_num
    integer    **Definition**
    Absolute value of the difference between the current period and the previous period
    **Range**
    N/A
  baseline_num_info.high_risk_num
    integer    **Definition**
    Number of high risks.
    **Range**
    N/A
  asset_num_info.total_risk_num
    integer    **Definition**
    Total number of risks.
    **Range**
    N/A
  asset_num_info.compare_status
    string    **Definition**
    Comparison with the previous period.
    **Range**
    - lower: decrease
    - increase: increase
    - equals: equal
  asset_num_info.compare_num
    integer    **Definition**
    Absolute value of the difference between the current period and the previous period
    **Range**
    N/A
  asset_num_info.high_risk_num
    integer    **Definition**
    Number of high risks.
    **Range**
    N/A
  asset_change_num
    integer    **Definition**
    Number of server asset change records.
    **Range**
    N/A
  app_num
    integer    **Definition**
    Pieces of software.
    **Range**
    N/A
  port_num
    integer    **Definition**
    Number of dangerous ports.
    **Range**
    N/A
  event_list.[N].severity
    string    **Definition**
    Risk level.
    **Range**
    - **high**
    - **medium**
    - **low**
    - **safe**
  event_list.[N].event_name
    string    **Definition**
    Alarm/Event name
    **Range**
    N/A
  event_list.[N].event_class_id
    string    **Definition**
    Alarm event class, which is used by the foreground to generate event names.
    **Range**
    N/A
  event_list.[N].attack_flag
    string    **Definition**
    Attack tag.
    **Range**
    N/A
  event_list.[N].attack_time
    integer    **Definition**
    Attack time.
    **Range**
    N/A
  event_list.[N].status
    string    **Definition**
    Handling Status
    **Range**
    - **unhandled**
    - **handled**
  vul_list.[N].vul_name
    string    **Definition**
    Vulnerability name.
    **Range**
    N/A
  vul_list.[N].vul_id
    string    **Definition**
    Vulnerability ID.
    **Range**
    N/A
  vul_list.[N].repair_necessity
    string    **Definition**
    Repair urgency.
    **Range**
    N/A
  vul_list.[N].scan_time
    integer    **Definition**
    Last scan time.
    **Range**
    N/A
  vul_list.[N].type
    string    **Definition**
    Vulnerability type.
    **Range**
    N/A
  vul_list.[N].repair_cmd
    string    **Definition**
    Fix command.
    **Range**
    N/A
  vul_list.[N].severity_level
    string    **Definition**
    Vulnerability risk level.
    **Range**
    - **Critical**: The CVSS score of the vulnerability is greater than or equal to 9, corresponding to the high risk level on the console.
    - **High**: The CVSS score of the vulnerability is greater than or equal to 7 and less than 9, corresponding to the medium risk level on the console.
    - **Medium**: The CVSS score of the vulnerability is greater than or equal to 4 and less than 7, corresponding to the medium risk level on the console.
    - **Low**: The CVSS score of the vulnerability is less than 4, corresponding to the low risk level on the console.
  security_config_list.[N].severity
    string    **Definition**
    Risk level.
    **Range**
    - **high**
    - **medium**
    - **low**
    - **safe**
  security_config_list.[N].check_name
    string    **Definition**
    Baseline Name
    **Range**
    N/A
  security_config_list.[N].check_rule_num
    integer    **Definition**
    Number of check items.
    **Range**
    N/A
  security_config_list.[N].failed_rule_num
    integer    **Definition**
    Number of risk items.
    **Range**
    N/A
  security_config_list.[N].scan_time
    integer    **Definition**
    Last scan time.
    **Range**
    N/A
  security_config_list.[N].check_type_desc
    string    **Definition**
    Baseline description
    **Range**
    N/A
  security_config_item_list.[N].check_name
    string    **Definition**
    Baseline Name
    **Range**
    N/A
  security_config_item_list.[N].check_item_rule
    string    **Definition**
    Check item rule.
    **Range**
    N/A
  security_config_item_list.[N].scan_result
    string    **Definition**
    Check result.
    **Range**
    - **pass**: passed
    - **failed**: failed
  pwd_policy_list.[N].min_length
    boolean    **Definition**
    Whether the minimum password length policy meets requirements
    **Range**
    - true: The requirement is met.
    - false: The requirement is not met.
  pwd_policy_list.[N].uppercase_letter
    boolean    **Definition**
    Whether the uppercase letter policy meets requirements
    **Range**
    - true: The requirement is met.
    - false: The requirement is not met.
  pwd_policy_list.[N].lowercase_letter
    boolean    **Definition**
    Whether the lowercase letter policy meets requirements
    **Range**
    - true: The requirement is met.
    - false: The requirement is not met.
  pwd_policy_list.[N].number
    boolean    **Definition**
    Whether the number policy meets requirements.
    **Range**
    - true: The requirement is met.
    - false: The requirement is not met.
  pwd_policy_list.[N].special_character
    boolean    **Definition**
    Whether the special character policy meets requirements
    **Range**
    - true: The requirement is met.
    - false: The requirement is not met.
  pwd_policy_list.[N].suggestion
    string    **Definition**
    Modification suggestion.
    **Range**
    N/A
  weak_pwd_list.[N].user_name
    string    **Definition**
    Name of an account using a weak password.
    **Range**
    N/A
  weak_pwd_list.[N].service_type
    string    **Definition**
    Account Type
    **Range**
    N/A
  weak_pwd_list.[N].duration
    integer    **Definition**
    Validity period of a weak password, in days
    **Range**
    N/A
  user_change_list.[N].change_type
    string    **Definition**
    Change type of a server account.
    **Range**
    - **add**
    - **delete**
    - **modify**
  user_change_list.[N].login_permission
    boolean    **Definition**
    Whether the user has the login permission.
    **Range**
    - **true**: The user has the login permission.
    - **false**: The user does not have the login permission.
  user_change_list.[N].root_permission
    boolean    **Definition**
    Whether a user has root permissions.
    **Range**
    - true: The user has the root permission.
    - false: The user does not have the root permission.
  user_change_list.[N].user_group_name
    string    **Definition**
    User groups
    **Range**
    N/A
  user_change_list.[N].user_home_dir
    string    **Definition**
    User directory.
    **Range**
    N/A
  user_change_list.[N].shell
    string    **Definition**
    User startup shell
    **Range**
    N/A
  user_change_list.[N].user_name
    string    **Definition**
    Username
    **Range**
    N/A
  user_change_list.[N].scan_time
    integer    **Definition**
    Latest scan time, which is a timestamp. The default value is millisecond.
    **Range**
    N/A
  port_list.[N].port
    integer    **Definition**
    Port number
    **Range**
    0-65535
  port_list.[N].type
    string    **Definition**
    Type.
    **Range**
    N/A
  port_list.[N].status
    string    **Definition**
    Port risk level.
    **Range**
    - **normal**: normal port
    - **danger**: dangerous port
    - **unknown**: unknown port
  port_list.[N].port_status
    integer    **Definition**
    Port status.
    **Range**
    - 0: not processed
    - 1: ignored
    - 2: No action is required.
  port_list.[N].port_desc
    string    **Definition**
    Port description.
    **Range**
    N/A
  app_list.[N].agent_id
    string    **Definition**
    agent ID
    **Range**
    N/A
  app_list.[N].host_id
    string    **Definition**
    Server IDs.
    **Range**
    N/A
  app_list.[N].host_name
    string    **Definition**
    Server Name
    **Range**
    N/A
  app_list.[N].host_ip
    string    **Definition**
    Server IP address
    **Range**
    N/A
  app_list.[N].app_name
    string    **Definition**
    Software name.
    **Range**
    N/A
  app_list.[N].version
    string    **Definition**
    Software version
    **Range**
    N/A
  app_list.[N].install_dir
    string    **Definition**
    Software installation path
    **Range**
    N/A
  app_list.[N].container_id
    string    **Definition**
    Container ID.
    **Range**
    N/A
  app_list.[N].container_name
    string    **Definition**
    Container name
    **Range**
    N/A
  app_list.[N].recent_scan_time
    integer    **Definition**
    Last scan time.
    **Range**
    N/A
  app_list.[N].update_time
    integer    **Definition**
    Update time.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_list": [
    {
      "app_name": "test-app"
    }
  ],
  "app_num": 1,
  "asset_change_num": 10,
  "asset_num_info": {},
  "baseline_num_info": {},
  "event_list": [],
  "event_num_info": {},
  "free": true,
  "host_result": {
    "host_info": {
      "host_id": "00433ab9-bfb4-44a5-a755-0c1b",
      "host_name": "hostName",
      "os_type": "linux",
      "private_ip": "1.1.1.1",
      "public_ip": "1.1.1.1"
    },
    "risk_num": 10,
    "risk_rating": 10,
    "scan_time": 1745051197000,
    "severity": "high"
  },
  "host_status": "ACTIVE",
  "port_list": [],
  "port_num": 10,
  "pwd_policy_list": [],
  "risk_num": 10,
  "risk_rating": 10,
  "scan_period_end": 1745051197000,
  "scan_period_start": 1745051197000,
  "scan_time": 1745051197000,
  "security_config_item_list": [],
  "security_config_list": [],
  "severity": "high",
  "user_change_list": [],
  "vul_list": [],
  "vul_num_info": {
    "compare_num": 10,
    "compare_status": "equals",
    "high_risk_num": 10,
    "total_risk_num": 20
  },
  "weak_pwd_list": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
