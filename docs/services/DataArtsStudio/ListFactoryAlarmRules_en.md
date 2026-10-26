# ListFactoryAlarmRules

This API is used to query the notification rule list.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/alarm/rules`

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
  --ding_name
    optional    string    query    Name of DingTalk Robot.
  --limit
    optional    integer    query    Page return results, specifying the maximum number of records per page. Range [1100], default is 10.
    
    Default value is 10.
  --name
    optional    string    query    Name of job/rule.
  --offset
    optional    integer    query    The number of pages in the pagination list is set to 0 by default. The value range is greater than or equal to 0.
  --remind_type
    optional    integer    query    Notification type:
    
    - 0: Running successfully.
    - 1: Running exception/failure.
    - 3: Not completed.
    - 4: Busy resources.
    - 5: The baseline task is abnormal.
    - 6: Baseline warning.
    - 7: The baseline is broken.
    - 8: Baseline intensification.
    - 9: Ensure that the homework warning time is not completed.
    - 10: Ensure that the promised homework deadline is not completed.
    - 11: Ensure homework failure.
    - 12: The cycle is not completed.
    - 13: Cancel the operation.
    - 14: The failed assignment was successfully rerun.
    - 15: job changes.
      Default query for all statuses.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListFactoryAlarmRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListFactoryAlarmRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ding_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "remind_type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListFactoryAlarmRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  alarm_rules_items_details.[N].name
    string    job name。
  alarm_rules_items_details.[N].id
    integer    ID， Not related to business.
  alarm_rules_items_details.[N].node_id
    integer    Assignment ID/Node Task ID.
  alarm_rules_items_details.[N].remind_type
    integer    Notification type, 0 is Completed; 1 is Abnormal operation; 3 is Not completed; 4 is Busy resources; 5-11 baseline related alarms.
  alarm_rules_items_details.[N].topic_name
    string    The topic name of the SMN service created by the tenant.
  alarm_rules_items_details.[N].urn
    string    Topic corresponds to URN.
  alarm_rules_items_details.[N].notify_type
    integer    Node type, 1 is job; 2 is Node tasks; 3 is Baseline task.
  alarm_rules_items_details.[N].display_number
    string    Responsible person's phone number.
  alarm_rules_items_details.[N].callee_number
    string    The phone number of the called party.
  alarm_rules_items_details.[N].complete_time
    string    Completion time.
  alarm_rules_items_details.[N].create_time
    integer    Create time.
  alarm_rules_items_details.[N].use_flag
    integer    Switch.
  alarm_rules_items_details.[N].create_user
    string    create user.
  alarm_rules_items_details.[N].rule_name
    string    rule name.
  alarm_rules_items_details.[N].alarm_periods.[N].complete_time
    string    Task completion time.
  alarm_rules_items_details.[N].alarm_periods.[N].period
    integer    period.
  alarm_rules_items_details.[N].job_directory.[N].directory_id
    string    directory id
  alarm_rules_items_details.[N].job_directory.[N].directory_name
    string    directory name.
  alarm_rules_items_details.[N].node_id_list.[N]
    array<integer>    Assignment ID/Node Task ID.
  alarm_rules_items_details.[N].node_name_list.[N]
    array<string>    Assignment Name/Assignment Name Node task name.
  alarm_rules_items_details.[N].add_mode
    string    Add type.
  alarm_rules_items_details.[N].subject_type
    string    Alarm object type.
  alarm_rules_items_details.[N].notify_method
    string    Alarm method.
  alarm_rules_items_details.[N].protocol
    string    Terminal protocol.
  alarm_rules_items_details.[N].other_persons
    string    CC person.
  alarm_rules_items_details.[N].max_send_times
    integer    Maximum number of notifications.
  alarm_rules_items_details.[N].send_interval
    integer    Minimum notification interval, in minutes.
  alarm_rules_items_details.[N].duty_schedule_id
    integer    duty schedule id
  alarm_rules_items_details.[N].smn_config_id
    string    smn configuration ID.
  alarm_rules_items_details.[N].enable_recovery
    boolean    Whether to enable recovery notification. When set to true, a recovery notification is sent after the job recovers successfully.
  alarm_rules_items_details.[N].enable_persistent_alarm
    boolean    Whether to enable persistent alarm. When set to true, alarm notifications are sent repeatedly at the specified interval.
  assurance_mission_commitment_time_not_completed_count
    integer    Ensure the number of unfinished assignments within the promised time.
  assurance_mission_failed_count
    integer    Ensure the number of failed assignments.
  assurance_mission_warning_time_not_completed_count
    integer    Ensure the number of unfinished homework warning times.
  baseline_error_count
    integer    The number of failed baseline homework.
  cancel_jobs_count
    integer    Number of homework cancellations.
  exception_count
    integer    Number of homework exceptions.
  modify_count
    integer    Modify the number of assignments.
  multi_period_unfinished_count
    integer    The number of unfinished assignments in multiple cycles.
  overload_count
    integer    The number of busy resource assignments.
  recover_jobs_count
    integer    The number of failed job recoveries.
  success_count
    integer    The number of successful assignments.
  total
    integer    The total number of assignments.
  total_all
    integer    Number of notification rules.
  unfinished_count
    integer    The number of unfinished assignments.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_rules_items_details": [
    {
      "add_mode": "SINGLE_ADD",
      "create_time": 1760691272215,
      "create_user": "ei_dlf_l00341563",
      "id": 241,
      "name": "job_7135",
      "node_id": 935258,
      "notify_method": "SUBJECT",
      "notify_type": 0,
      "remind_type": 14,
      "topic_name": "HEHAO",
      "urn": "urn:smn:cn-north-7:62099355b894428e8916573ae635f1f9:HEHAO",
      "use_flag": 1
    },
    {
      "create_time": 1760690794536,
      "create_user": "ei_dlf_l00341563",
      "duty_schedule_id": 1,
      "enable_persistent_alarm": false,
      "enable_recovery": true,
      "id": 239,
      "max_send_times": 1,
      "name": "job_7135",
      "node_id": 935259,
      "notify_method": "DUTY_SCHEDULE",
      "notify_type": 0,
      "protocol": "[\"sms\",\"email\",\"callnotify\"]",
      "remind_type": 1,
      "send_interval": 60,
      "use_flag": 1
    },
    {
      "create_time": 1760690765236,
      "create_user": "ei_dlf_l00341563",
      "id": 237,
      "max_send_times": 1,
      "name": "job_7135",
      "node_id": 935252,
      "notify_method": "DINGDING",
      "notify_type": 0,
      "remind_type": 1,
      "send_interval": 60,
      "smn_config_id": "455d4dea49502f1d2042c5c726896e23",
      "use_flag": 1
    },
    {
      "alarm_periods": [
        {
          "complete_time": "00:00",
          "period": 1
        },
        {
          "complete_time": "01:00",
          "period": 2
        }
      ],
      "create_time": 1760689768593,
      "create_user": "ei_dlf_l00341563",
      "id": 231,
      "node_id": -2,
      "node_id_list": [
        935252
      ],
      "node_name_list": [
        "job_7135"
      ],
      "notify_method": "OWNER",
      "notify_type": 0,
      "other_persons": "[\"admin_01\",\"arongtest002\"]",
      "protocol": "[\"sms\",\"callnotify\",\"email\"]",
      "remind_type": 12,
      "rule_name": "ttttt",
      "use_flag": 1
    }
  ],
  "assurance_mission_commitment_time_not_completed_count": 0,
  "assurance_mission_failed_count": 0,
  "assurance_mission_warning_time_not_completed_count": 0,
  "baseline_error_count": 0,
  "cancel_jobs_count": 1,
  "exception_count": 4,
  "modify_count": 0,
  "multi_period_unfinished_count": 1,
  "overload_count": 0,
  "recover_jobs_count": 3,
  "success_count": 1,
  "total": 4,
  "total_all": 4,
  "unfinished_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.5013",
  "error_msg": "The request param is invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
