# CreateFactoryBaseline

Create a baseline task.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/factory/aiops/{{instance_id}}/baseline`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --instance_id
    required    string    path    DataArts Studio InstanceId.
  --alarm_enable
    required    boolean    body    Whether the alarm is turned on, with a value of true or false, and the default is true.
  --baseline_alarm_enable
    required    boolean    body    Whether the baseline alarm is turned on, with values of true or false.
  --buffer
    required    integer    body    Warning margin. The unit is milliseconds, with a value range between 0 and 86400000, and it must be an integer number of milliseconds at the minute level.
  --enable
    required    boolean    body    Whether it is effective or not, the value is true or false. The default is true.
  --name
    required    string    body    Baseline task name. It can only contain English letters, numbers, Chinese characters, hyphens, underscores, and dots, and its length should not exceed 128 characters.
  --owner_name
    required    string    body    owner name.
  --priority
    required    integer    body    Priority, with a value range of 1 to 5.
  --sign_enable
    required    boolean    body    Whether the baseline signing is enabled, with a value of true or false. The default is false.
  --sla_hour
    required    string    body    The promised hours for the space baseline.
  --sla_min
    required    string    body    The sky baseline commitment is in minutes.
  --sla_task_ids.[N]
    required    array<string>    body    Ensure the list of job IDs.
  --type
    required    string    body    Baseline task type. The values are DAY and HOUR.
  --workspace_id
    required    string    body    workspace id.
  --event_alarm.[N]
    optional    array<string>    body    The event alarm activation type, with values of ERROR, and SLOW_DOWN.
  --event_smn_topics.[N].duty_schedule_name
    optional    string    body    duty schedule name.
  --event_smn_topics.[N].max_send_times
    optional    integer    body    The maximum alarm count, with a value ranging from 1 to 50.
  --event_smn_topics.[N].name
    optional    string    body    topic name
  --event_smn_topics.[N].notify_method
    optional    string    body    Alarm method: subject, responsible person, duty roster, and DingTalk robot, with values as follows:
    - SUBJECT: SUBJECT
    - OWNER: OWNER
    - DUTY_SCHEDULE: DUTY SCHEDULE
    - DINGDING: DINGDING
  --event_smn_topics.[N].other_persons
    optional    string    body    CC recipients, example: ["lin", "hua"]
  --event_smn_topics.[N].protocol
    optional    string    body    Alert protocol: SMS, email, phone. Example: ["email"] "email": email transmission protocol, "sms": SMS transmission protocol, "callnotify": voice, "dingding": personal DingTalk.
  --event_smn_topics.[N].send_interval
    optional    integer    body    The alarm interval, with values ranging from 5 to 60, is measured in minutes.
  --event_smn_topics.[N].smn_config_name
    optional    string    body    Robot name.
  --event_smn_topics.[N].urn
    optional    string    body    smn urn.
  --period.[N].period_num
    optional    integer    body    The period, with a value ranging from 1 to 24.
  --period.[N].period_time
    optional    string    body    Hour:minute, example: 00:59
  --smn_topics.[N].duty_schedule_name
    optional    string    body    duty schedule name.
  --smn_topics.[N].max_send_times
    optional    integer    body    The maximum alarm count, with a value ranging from 1 to 50.
  --smn_topics.[N].name
    optional    string    body    topic name
  --smn_topics.[N].notify_method
    optional    string    body    Alarm method: subject, responsible person, duty roster, and DingTalk robot, with values as follows:
    - SUBJECT: SUBJECT
    - OWNER: OWNER
    - DUTY_SCHEDULE: DUTY SCHEDULE
    - DINGDING: DINGDING
  --smn_topics.[N].other_persons
    optional    string    body    CC recipients, example: ["lin", "hua"]
  --smn_topics.[N].protocol
    optional    string    body    Alert protocol: SMS, email, phone. Example: ["email"] "email": email transmission protocol, "sms": SMS transmission protocol, "callnotify": voice, "dingding": personal DingTalk.
  --smn_topics.[N].send_interval
    optional    integer    body    The alarm interval, with values ranging from 5 to 60, is measured in minutes.
  --smn_topics.[N].smn_config_name
    optional    string    body    Robot name.
  --smn_topics.[N].urn
    optional    string    body    smn urn.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateFactoryBaseline --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateFactoryBaseline --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_enable": true,
    "baseline_alarm_enable": true,
    "buffer": 3600000,
    "enable": true,
    "event_alarm": [
      {}
    ],
    "event_smn_topics": [
      {
        "duty_schedule_name": "444",
        "max_send_times": 1,
        "name": "null",
        "notify_method": "DUTY_SCHEDULE",
        "other_persons": "null",
        "protocol": "[\"sms\",\"email\",\"callnotify\"]",
        "send_interval": 60,
        "smn_config_name": "null",
        "urn": "null"
      }
    ],
    "name": "3333334454",
    "owner_name": "zhuangzhaodian",
    "period": [
      {
        "period_num": 0,
        "period_time": "string"
      }
    ],
    "priority": 3,
    "sign_enable": false,
    "sla_hour": "00",
    "sla_min": "00",
    "sla_task_ids": [
      {}
    ],
    "smn_topics": [
      {
        "duty_schedule_name": "444",
        "max_send_times": 1,
        "name": "null",
        "notify_method": "DUTY_SCHEDULE",
        "other_persons": "null",
        "protocol": "[\"sms\",\"email\",\"callnotify\"]",
        "send_interval": 60,
        "smn_config_name": "null",
        "urn": "null"
      }
    ],
    "type": "DAY",
    "workspace_id": "62fbba734e634c5087656fc3ff7adf34"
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
hcloud DataArtsStudio CreateFactoryBaseline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.21203",
  "error_msg": "The value of parameter [owner_name] does not exist, please check again its value."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
