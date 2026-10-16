# ShowProtectStatistics

This API is used to query the protection period, virus database update time, vulnerability database update time, and accumulated number of records of each module.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/overview/protection/statistics`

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
hcloud HSS ShowProtectStatistics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  vul_library_update_time
    integer    **Definition**
    Vulnerability database update time.
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  protect_days
    integer    **Definition**
    Protection period, in days
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  threat_library_update_time
    integer    **Definition**
    Last virus database update
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  vul_detected_total_num
    integer    **Definition**
    Accumulated number of detected vulnerabilities.
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  baseline_detected_total_num
    integer    **Definition**
    Accumulated number of checked baseline items.
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  finger_scan_total_num
    integer    **Definition**
    Accumulated number of scanned fingerprints.
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  alarm_detected_total_num
    integer    **Definition**
    Accumulated number of intrusion detection alarms.
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  ransomware_alarm_detected_total_num
    integer    **Definition**
    Accumulated number of ransomware alarms.
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  file_alarm_detected_total_num
    integer    **Definition**
    Accumulated number of file change alarms detected by file integrity monitoring.
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  rasp_alarm_detected_total_num
    integer    **Definition**
    Accumulated number of application protection alarms.
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  wtp_alarm_detected_total_num
    integer    **Definition**
    Accumulated number of blocked web tamper protection attacks.
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  image_risk_total_num
    integer    **Definition**
    Accumulated number of detected container image security risks.
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  container_alarm_total_num
    integer    **Definition**
    Accumulated number of container alarms detected by container security.
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  container_firewall_policy_total_num
    integer    **Definition**
    Accumulated number of container firewall policies.
    **Range**
    Minimum value: 0; maximum value: 4071095999000
  auto_kill_virus_status
    boolean    **Definition**
    Whether to enable automatic malicious process detection and removal.
    **Range**
    - **true**
    - **false**
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
