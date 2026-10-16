# ListAlarmTopicConfigInfoNew

Obtaining Instance Alarm Configurations

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v2/{{project_id}}/audit/{{instance_id}}/alarm/topic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud DBSS ListAlarmTopicConfigInfoNew --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  alarm_cpu
    string    Specifies the CPU alarm threshold.
  alarm_disk
    string    Specifies the disk alarm threshold.
  alarm_memory
    string    Specifies the memory alarm threshold.
  alarm_num
    string    Daily alarms
  alarm_risk.[N]
    array<string>    Alarm severity
    - high: high
    - medium: medium
    - low: low
  alarm_switch
    string    Notification switch
    - ON: enabled
    - OFF: disabled
  alarm_topic_urn
    string    URN of the notification topic. You can call the SMN API to obtain the URN.
  smn_effective
    boolean    Specifies whether SMN subscription is supported. The options are as follows:
    - **true**: Yes
    - **false**: No
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_cpu": 80,
  "alarm_disk": 80,
  "alarm_memory": 80,
  "alarm_num": 10,
  "alarm_risk": [
    "high",
    "low"
  ],
  "alarm_switch": "OFF",
  "alarm_topic_urn": "urn:smn:cn-north-7:b9351f98c724428xxxxxxxxx:DBSS-Message",
  "smn_effective": false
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
### Error response example (HTTP 401)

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
