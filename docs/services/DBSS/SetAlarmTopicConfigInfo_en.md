# SetAlarmTopicConfigInfo

This API is used to set instance alarm configurations.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{instance_id}}/audit/alarm/topic`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS SetAlarmTopicConfigInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS SetAlarmTopicConfigInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_cpu": 80,
    "alarm_disk": 80,
    "alarm_memory": 80,
    "alarm_num": 10,
    "alarm_risk": [
      {}
    ],
    "alarm_switch": "string",
    "alarm_topic_urn": "urn:smn:cn-north-7:b9351f98c724428xxxxxxxxx:DBSS-Message"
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
hcloud DBSS SetAlarmTopicConfigInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
