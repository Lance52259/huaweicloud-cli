# SetAlarmTopicConfigInfo

This API is used to set instance alarm configurations.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{instance_id}}/audit/alarm/topic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    **Constraints**
    N/A
    **Range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    **Default Value**:
    N/A
  --alarm_cpu
    required    integer    body    Specifies the CPU alarm threshold.
  --alarm_disk
    required    integer    body    Specifies the disk alarm threshold.
  --alarm_memory
    required    integer    body    Specifies the memory alarm threshold.
  --alarm_num
    required    integer    body    Daily alarms
  --alarm_switch
    required    string    body    Notification switch
    - ON: enabled
    - OFF: disabled
  --alarm_risk.[N]
    optional    array<string>    body    Alarm severity. The default value is empty.
    - high: high
    - medium: medium
    - low: low
  --alarm_topic_urn
    optional    string    body    Notification topic URN, which is obtained by calling the SMN API. This field is mandatory when alarm_switch is set to ON.
```

## Examples

1. Run `hcloud DBSS SetAlarmTopicConfigInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS SetAlarmTopicConfigInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "alarm_cpu": 1,
    "alarm_disk": 1,
    "alarm_memory": 1,
    "alarm_num": 1,
    "alarm_risk": [
      {}
    ],
    "alarm_switch": "value",
    "alarm_topic_urn": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS SetAlarmTopicConfigInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Status. The options are as follows:
    - **success**
    - **fail**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "success"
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
