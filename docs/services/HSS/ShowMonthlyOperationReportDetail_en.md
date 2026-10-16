# ShowMonthlyOperationReportDetail

This API is used to query the details of a monthly operations report.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/operational-report/reports/{{report_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --report_id
    required    string    path    **Definition**
    reportId, which indicates the year and month the monthly operations report was generated.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 32 characters
    **Default Value**
    N/A
```

## Examples

```bash
hcloud HSS ShowMonthlyOperationReportDetail --cli-profile=profileName --project_id=value --report_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  operation_summary_info.hss_visit_days
    integer    **Definition**
    Number of days when a user accesses HSS
    **Range**
    Minimum value: 0; maximum value: 365
  operation_summary_info.workload_beat_rate
    number    **Definition**
    The percentage of users whose vulnerability or alarm handling performance is lower than the current user's performance. (The higher percentage is displayed.)
    **Range**
    Minimum value: 0; maximum value: 1
  operation_summary_info.user_name
    string    **Definition**
    Username
    **Range**
    Length: 0 to 128 characters
  operation_summary_info.current_month_start
    integer    **Definition**
    Timestamp at the beginning of the current month.
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  operation_summary_info.current_month_end
    integer    **Definition**
    Timestamp at the end of the current month.
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  operation_summary_info.handled_security_event_num
    integer    **Definition**
    Number of handled security events.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  operation_summary_info.total_workload_beat_rate
    number    **Definition**
    The percentage of users whose security issue handling performance is lower than the current user's performance.
    **Range**
    Minimum value: 0; maximum value: 1
  operation_summary_info.title
    string    **Definition**
    Title
    **Range**
    - **vul-fix-master**: Master of Vulnerability Management
    - **vul-fix-expert**: Vulnerability Virtuoso
    - **baseline-handle**: Master of Secure Configurations
    - **malware-file**: Antivirus Pioneer
    - **ransomware-event**: Ransomware Fighter
    - **web-tamper-event**: Website Guardian
  operation_summary_info.report_id
    string    **Definition**
    Time string.
    **Range**
    Length: 0 to 32 characters
  operation_summary_info.current_month
    integer    **Definition**
    Current month.
    **Range**
    Minimum value: 1; maximum value: 12
  operation_summary_info.work
    string    **Definition**
    Handled security issue type. (The type with the highest percentage of users whose performance is lower than the current user's performance is displayed.)
    **Range**
    -**vul-fix**: vulnerability fixing
    - **baseline-handle**: baseline handling
    - **event-handle**: intrusion handling
  operation_summary_info.create_time
    integer    **Definition**
    Report generation timestamp.
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  protect_info.cover_area_info.protect_host_num
    integer    **Definition**
    Number of protected servers.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  protect_info.cover_area_info.un_protect_host_num
    integer    **Definition**
    Number of unprotected servers.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  protect_info.cover_area_info.protect_rate
    number    **Definition**
    Protection rate.
    **Range**
    Minimum value: 0; maximum value: 1
  protect_info.cover_area_info.beat_rate
    number    **Definition**
    Percentage of users whose performance is lower than the current user's performance.
    **Range**
    Minimum value: 0; maximum value: 1
  protect_info.config_info.un_upgrade_agent_host_num
    integer    **Definition**
    Number of servers where the agent is not upgraded.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  protect_info.config_info.auto_upgrade_agent_enable
    boolean    **Definition**
    Whether to enable automatic upgrade.
    **Range**
      - **true**
      - **false**
  protect_info.config_info.user_open_auto_upgrade_agent_rate
    number    **Definition**
    Percentage of users who enabled automatic upgrade.
    **Range**
    Minimum value: 0; maximum value: 1
  protect_info.config_info.un_open_ransomware_policy_host_num
    integer    **Definition**
    Number of servers where no ransomware prevention policies are enabled.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  protect_info.config_info.to_be_optimized_ransomware_policy_host_num
    integer    **Definition**
    Number of servers where ransomware prevention is not enabled (to be optimized).
    **Range**
    Minimum value: 0; maximum value: 2147483647
  protect_info.config_info.user_open_ransomware_backup_rate
    number    **Definition**
    Percentage of users who enabled backup.
    **Range**
    Minimum value: 0; maximum value: 1
  protect_info.config_info.un_open_two_factor_login_host_num
    integer    **Definition**
    Number of servers where 2FA is not enabled.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  protect_info.config_info.user_open_two_factor_login_rate
    number    **Definition**
    Percentage of users who enabled 2FA.
    **Range**
    Minimum value: 0; maximum value: 1
  protect_info.config_info.un_virus_kill_host_num
    integer    **Definition**
    Number of servers where no virus scan is performed.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  protect_info.config_info.virus_kill_host_num
    integer    **Definition**
    Number of servers where virus scan is performed.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  protect_info.config_info.malware_collect_enable
    boolean    **Definition**
    Whether cloud scan is enabled.
    **Range**
      - **true**
      - **false**
  protect_info.config_info.user_open_malware_collect_rate
    number    **Definition**
    Percentage of users who enabled cloud scan.
    **Range**
    Minimum value: 0; maximum value: 1
  protect_info.config_info.container_image_scan_freq
    number    **Definition**
    Container image scan frequency.
    **Range**
    Minimum value: 0; maximum value: 128
  protect_info.config_info.container_image_scan_freq_beat_rate
    number    **Definition**
    Percentage of users whose container image scan frequency is lower than the current user's frequency.
    **Range**
    Minimum value: 0; maximum value: 1
  protect_info.config_info.need_open_config_num
    integer    **Definition**
    Number of enabled settings.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  protect_info.config_info.container_image_scan_total_num
    integer    **Definition**
    Number of scanned images.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  protect_info.quota_info.expired_quota_num
    integer    **Definition**
    Expired quota
    **Range**
    Minimum value: 0; maximum value: 2147483647
  protect_info.quota_info.about_to_expire_quota_num
    integer    **Definition**
    Quota that is about to expire
    **Range**
    Minimum value: 0; maximum value: 2147483647
  protect_info.quota_info.user_use_enterprise_rate
    number    **Definition**
    Percentage of users using the enterprise edition
    **Range**
    Minimum value: 0; maximum value: 1
  risk_handle_info.free_report_info.free_check_host_num
    integer    **Definition**
    Number of servers that use free health check
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.vul_info.vul_scan_task_num
    integer    **Definition**
    Number of vulnerability scan tasks
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.vul_info.vul_num
    integer    **Definition**
    Number of detected vulnerabilities
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.vul_info.handled_vul_num
    integer    **Definition**
    Number of handled vulnerabilities
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.vul_info.handled_rate
    number    **Definition**
    Handling rate
    **Range**
    Minimum value: 0; maximum value: 1
  risk_handle_info.vul_info.beat_rate
    number    **Definition**
    Percentage of users whose issue handling rate is lower than the current user's rate.
    **Range**
    Minimum value: 0; maximum value: 1
  risk_handle_info.vul_info.new_urgent_vul_num
    integer    **Definition**
    Number of new emergency vulnerabilities
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.base_line_info.config_risk_host_num
    integer    **Definition**
    Number of Servers with unsafe settings
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.base_line_info.config_risk_num
    integer    **Definition**
    Number of unsafe settings
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.base_line_info.passed_rate
    number    **Definition**
    Pass rate
    **Range**
    Minimum value: 0; maximum value: 1
  risk_handle_info.base_line_info.beat_rate
    number    **Definition**
    Percentage of users whose check passing rate is lower than the current user's rate.
    **Range**
    Minimum value: 0; maximum value: 1
  risk_handle_info.base_line_info.weak_pwd_num
    integer    **Definition**
    Number of weak passwords
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.base_line_info.passed_num
    integer    **Definition**
    Number of safe items.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.base_line_info.total_config_risk_num
    integer    **Definition**
    Total number of risks
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.base_line_info.version_recommend
    string    **Definition**
    Recommended edition. Only the enterprise edition (hss.version.enterprise) is supported.
    **Range**
    Length: 1 to 32 characters
  risk_handle_info.alarm_info.alarm_num
    integer    **Definition**
    Number of attacks and abnormal behaviors.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.alarm_info.malware_file_num
    integer    **Definition**
    Number of virus files.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.alarm_info.auto_block_num
    integer    **Definition**
    Number of blocked items.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.alarm_info.manual_handle_num
    integer    **Definition**
    Number of manually handled items.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.alarm_info.auto_handle_num
    integer    **Definition**
    Number of automatically handled items.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.alarm_info.handle_rate
    number    **Definition**
    Average handling rate.
    **Range**
    Minimum value: 0; maximum value: 1
  risk_handle_info.alarm_info.beat_rate
    number    **Definition**
    Percentage of users whose average handling rate is lower than the current user's rate.
    **Range**
    Minimum value: 0; maximum value: 1
  risk_handle_info.alarm_info.virus_kill_config_enable
    boolean    **Definition**
    Whether to enable isolation and killing.
    **Range**
     - **true**
     - **false**
  risk_handle_info.alarm_info.user_open_virus_kill_rate
    number    **Definition**
    Percentage of users who enabled isolation and killing.
    **Range**
    Minimum value: 0; maximum value: 1
  risk_handle_info.alarm_info.alarm_notify_config_enable
    boolean    **Definition**
    Whether to enable alarm notifications.
    **Range**
     - **true**
     - **false**
  risk_handle_info.alarm_info.user_open_alarm_notify_rate
    number    **Definition**
    Percentage of users who enabled alarm notifications.
    **Range**
    Minimum value: 0; maximum value: 1
  risk_handle_info.alarm_info.ransomware_event_num
    integer    **Definition**
    Number of ransomware attacks
    **Range**
    Minimum value: 0; maximum value: 2147483647
  risk_handle_info.alarm_info.ransomware_event_host_list.[N]
    array<string>    **Definition**
    List of servers under ransomware attacks
    **Range**
    Minimum value: 0; maximum value: 10000
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operation_summary_info": {
    "create_time": 1756659606563,
    "current_month": 8,
    "current_month_end": 1756655999999,
    "current_month_start": 1753977600000,
    "handled_security_event_num": 2025,
    "hss_visit_days": 31,
    "report_id": "2025-08",
    "title": "malware-file",
    "total_workload_beat_rate": 0.974359,
    "user_name": "scc_hss_g00840938_01",
    "work": "event-handle",
    "workload_beat_rate": 0.99
  },
  "protect_info": {
    "config_info": {
      "auto_upgrade_agent_enable": false,
      "container_image_scan_freq": 3.7,
      "container_image_scan_freq_beat_rate": 0.974359,
      "container_image_scan_total_num": 776,
      "malware_collect_enable": true,
      "need_open_config_num": 4,
      "to_be_optimized_ransomware_policy_host_num": 0,
      "un_open_ransomware_policy_host_num": 0,
      "un_open_two_factor_login_host_num": 43,
      "un_upgrade_agent_host_num": 3,
      "un_virus_kill_host_num": 147,
      "user_open_auto_upgrade_agent_rate": 0.5641026,
      "user_open_malware_collect_rate": 0.5641026,
      "user_open_ransomware_backup_rate": 0.5,
      "user_open_two_factor_login_rate": 0.51282054,
      "virus_kill_host_num": 0
    },
    "cover_area_info": {
      "beat_rate": 0.61538464,
      "protect_host_num": 32,
      "protect_rate": 0.2,
      "un_protect_host_num": 128
    },
    "quota_info": {
      "about_to_expire_quota_num": 0,
      "expired_quota_num": 0,
      "user_use_enterprise_rate": 0.5897436
    }
  },
  "risk_handle_info": {
    "alarm_info": {
      "alarm_notify_config_enable": false,
      "alarm_num": 14576,
      "auto_block_num": 110,
      "auto_handle_num": 1716,
      "beat_rate": 0.974359,
      "handle_rate": 0.13441554,
      "malware_file_num": 1687,
      "manual_handle_num": 470,
      "ransomware_event_host_list": [
        "15695431-xxxx-xxxx-xxxx-f3e69716f",
        "4f3388da-xxxx-xxxx-xxxx-9d559bc91112"
      ],
      "ransomware_event_num": 1831,
      "user_open_alarm_notify_rate": 0.53846157,
      "user_open_virus_kill_rate": 0.5641026,
      "virus_kill_config_enable": true
    },
    "base_line_info": {
      "beat_rate": 0.71794873,
      "config_risk_host_num": 22,
      "config_risk_num": 652,
      "passed_num": 1398,
      "passed_rate": 0.6819512,
      "total_config_risk_num": 2050,
      "version_recommend": "hss.version.enterprise",
      "weak_pwd_num": 11
    },
    "free_report_info": {
      "free_check_host_num": 1
    },
    "vul_info": {
      "beat_rate": 0.974359,
      "handled_rate": 0.010559425,
      "handled_vul_num": 47,
      "new_urgent_vul_num": 0,
      "vul_num": 4451,
      "vul_scan_task_num": 70
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
