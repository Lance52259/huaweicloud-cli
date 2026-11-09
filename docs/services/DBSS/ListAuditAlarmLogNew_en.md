# ListAuditAlarmLogNew

Querying Audit Alarm Information

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v2/{{project_id}}/audit/{{instance_id}}/alarm-log`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    ** Parameter description**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    ** Restrictions**:
    N/A
    ** Value range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    ** Default value**:
    N/A
  --page
    required    integer    body    Page number
  --size
    required    integer    body    Number of records on each page.
  --risk.[N]
    optional    array<string>    body    Risk level. The options are as follows:
    - **LOW**
    - **MEDIUM**
    - **HIGH**
  --status
    optional    string    body    Alarm confirmation status.
    - DONE: confirmed
    - UNDO: unconfirmed
  --time.end_time
    optional    string    body    End time, which must be in pairs with start_time. The format must be yyyy-MM-dd HH:mm:ss. Time when an action occurred, in UTC time.
  --time.start_time
    optional    string    body    Start time, which must be in pairs with end_time. The format must be yyyy-MM-dd HH:mm:ss. Time when an action occurred, in UTC time.
  --time.time_range
    optional    string    body    Time range. This parameter cannot be used together with start_time and end_time. If they are used together, this parameter has a higher priority. The value can be: Enumerated values:
    - HALF_HOUR: half an hour
    - HOUR: 1 hour
    - THREE_HOUR: 3 hours
    - TWELVE_HOUR: 12 hours
    - DAY: 1 day
    - WEEK: 1 week
    - MONTH: one month
  --type
    optional    string    body    Alarm type. The options are as follows:
    - RISK_RULE: risk rule
    - RISK_CPU: Threshold-crossing for CPU usage
    - RISK_MEMORY: The memory usage exceeds the threshold.
    - RISK_DISK: Threshold-crossing for disk usage
    - RISK_DISK_CAPACITY: The disk capacity is less than six months.
    - RISK_BACKUP: Backup failed.
    - AUDIT_QPS_OVERFLOW: delay alarm when the traffic exceeds the threshold
    - RISK_AGENT: The agent is abnormal.
    - AUDIT_BACKUP_FAILED: Instances failed to be backed up (O&M)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS ListAuditAlarmLogNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS ListAuditAlarmLogNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "page": 1,
    "risk": [
      {}
    ],
    "size": 100,
    "status": "value",
    "time": {
      "end_time": "value",
      "start_time": "value",
      "time_range": "DAY"
    },
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS ListAuditAlarmLogNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of records.
  alarm_log.[N].id
    string    Alarm ID
  alarm_log.[N].alarm_life
    string    Alarm status. The options are as follows:
    - ON
    - OFF
  alarm_log.[N].send_email
    boolean    Whether to send an email.
  alarm_log.[N].alarm_time
    string    Alarm occurrence time
  alarm_log.[N].alarm_type
    string    Alarm type. The options are as follows:
    - RISK_RULE: risk rule
    - RISK_CPU: Threshold-crossing for CPU usage
    - RISK_MEMORY: The memory usage exceeds the threshold.
    - RISK_DISK: Threshold-crossing for disk usage
    - RISK_DISK_CAPACITY: The disk capacity is less than six months.
    - RISK_BACKUP: Backup failed.
    - AUDIT_QPS_OVERFLOW: delay alarm when the traffic exceeds the threshold
    - RISK_AGENT: The agent is abnormal.
    - AUDIT_BACKUP_FAILED: Instances failed to be backed up (O&M)
  alarm_log.[N].alarm_fix_time
    string    Time when the alarm is cleared.
  alarm_log.[N].alarm_status
    string    Alarm confirmation status. The options are as follows:
    - DONE: confirmed
    - UNDO: unconfirmed
  alarm_log.[N].alarm_risk
    string    Alarm risk level. The value can be:
    - LOW
    - MEDIUM
    - HIGH
  alarm_log.[N].alarm_description
    string    Alarm description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_log": [
    {
      "alarm_description": "DISK USAGE 5%",
      "alarm_fix_time": null,
      "alarm_life": "ON",
      "alarm_risk": "HIGH",
      "alarm_status": "UNDO",
      "alarm_time": "2024-04-25 06:55:00",
      "alarm_type": "RISK_DISK",
      "id": "99AJFI8BZEbGVdGbOczC",
      "send_email": true
    },
    {
      "alarm_description": "MEMORY USAGE 53.54%",
      "alarm_fix_time": null,
      "alarm_life": "ON",
      "alarm_risk": "HIGH",
      "alarm_status": "UNDO",
      "alarm_time": "2024-04-25 06:55:00",
      "alarm_type": "RISK_MEMORY",
      "id": "9tAJFI8BZEbGVdGbOcy4",
      "send_email": true
    },
    {
      "alarm_description": "CPU USAGE 1.0%",
      "alarm_fix_time": null,
      "alarm_life": "ON",
      "alarm_risk": "HIGH",
      "alarm_status": "UNDO",
      "alarm_time": "2024-04-25 06:55:00",
      "alarm_type": "RISK_CPU",
      "id": "9dAJFI8BZEbGVdGbOcyq",
      "send_email": true
    }
  ],
  "total_num": 3
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
