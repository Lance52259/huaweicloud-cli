# ListSearchFactoryBaselines

Query the list of baseline tasks.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/aiops/{{instance_id}}/baseline`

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
  --workspace_id
    required    string    query    workspace id.
  --enable
    optional    boolean    query    Enable the baseline task.
    true: Enable the baseline task, and the system will monitor the baseline task and all upstream tasks in its dependency chain.
    false: Close the baseline task, and the system will not monitor the baseline task and all upstream tasks in its dependency chain.
    Default query is for all.
  --limit
    optional    integer    query    Return results in pages, specifying the maximum number of records per page. Range: [1,100]
    Default value: 10
  --name
    optional    string    query    baseline name.
  --offset
    optional    integer    query    The default value of the page count in a paged list is 1. The value range is greater than or equal to 1.
  --order_by
    optional    string    query    Sorting rules, with values as follows:
    - priority asc: In ascending order of priority.
    - priority desc: Descending order by priority.
    Default is not sorted.
  --owner_name
    optional    string    query    owner name.
  --priority
    optional    integer    query    Priority, with values of 1/2/3/4/5, defaults to querying all priorities. When querying priorities 1/2/3 simultaneously, the sample is as follows, priority=1&priority=2&priority=3.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSearchFactoryBaselines --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSearchFactoryBaselines --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "enable": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "owner_name": "value",
    "priority": 1,
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSearchFactoryBaselines --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  baselines.[N].id
    string    baseline task id.
  baselines.[N].name
    string    baseline task name.
  baselines.[N].version
    integer    baseline task version.
  baselines.[N].create_time
    integer    Create a timestamp with units of milliseconds.
  baselines.[N].last_update_time
    integer    Last updated timestamp, in milliseconds.
  baselines.[N].type
    string    Baseline task type.
  baselines.[N].owner_id
    string    owner id
  baselines.[N].owner_name
    string    owner name
  baselines.[N].domain_id
    string    domain id
  baselines.[N].domain_name
    string    domain name.
  baselines.[N].project_id
    string    project id
  baselines.[N].instance_id
    string    DataArts Studio Instance ID.
  baselines.[N].workspace_id
    string    workspace id.
  baselines.[N].sla_task_ids.[N]
    array<string>    Ensure the list of job IDs.
  baselines.[N].priority
    integer    priority
  baselines.[N].sla_min
    integer    Baseline commitment minutes.
  baselines.[N].buffer
    integer    Warning margin.
  baselines.[N].sla_hour
    integer    Baseline commitment hours.
  baselines.[N].exp_min
    integer    Baseline warning minutes.
  baselines.[N].exp_hour
    integer    Baseline warning hours.
  baselines.[N].hour_exp_detail
    string    Warning time configuration for hourly baseline (JSON format), with key as cycle number and value in hh: mm format. The value range of hh is [0,47], and the value range of mm is [0,59].
  baselines.[N].hour_sla_detail
    string    The commitment time configuration for the hourly baseline (in JSON format), with the key as the cycle number and the value in hh: mm format. The value range of hh is [0,47], and the value range of mm is [0,59].
  baselines.[N].enable
    boolean    Is it effective.
  baselines.[N].alarm_enable
    boolean    Is the alarm turned on.
  baselines.[N].baseline_alarm_enable
    boolean    Is the baseline alarm turned on.
  baselines.[N].smn_topics.[N].name
    string    name
  baselines.[N].smn_topics.[N].urn
    string    smn urn。
  baselines.[N].smn_topics.[N].notify_method
    string    Alarm methods: subject, responsible person, duty roster, and DingTalk robot.
  baselines.[N].smn_topics.[N].protocol
    string    Alarm protocols: SMS, email, phone, example: ["email"] "email": email transmission protocol, "SMS": SMS transmission protocol, "callnotify": voice, "ding": personal DingTalk.
  baselines.[N].smn_topics.[N].other_persons
    string    CC recipient, example: ["lin", "hua"].
  baselines.[N].smn_topics.[N].max_send_times
    integer    max send times
  baselines.[N].smn_topics.[N].send_interval
    integer    send interval
  baselines.[N].smn_topics.[N].duty_schedule_id
    integer    duty schedule id
  baselines.[N].smn_topics.[N].duty_schedule_name
    string    duty schedule name
  baselines.[N].smn_topics.[N].smn_config_id
    string    Robot id.
  baselines.[N].smn_topics.[N].smn_config_name
    string    Robot name.
  baselines.[N].event_alarm.[N]
    array<string>    Event alarm activation type.
  baselines.[N].event_smn_topics.[N].name
    string    name
  baselines.[N].event_smn_topics.[N].urn
    string    smn urn。
  baselines.[N].event_smn_topics.[N].notify_method
    string    Alarm methods: subject, responsible person, duty roster, and DingTalk robot.
  baselines.[N].event_smn_topics.[N].protocol
    string    Alarm protocols: SMS, email, phone, example: ["email"] "email": email transmission protocol, "SMS": SMS transmission protocol, "callnotify": voice, "ding": personal DingTalk.
  baselines.[N].event_smn_topics.[N].other_persons
    string    CC recipient, example: ["lin", "hua"].
  baselines.[N].event_smn_topics.[N].max_send_times
    integer    max send times
  baselines.[N].event_smn_topics.[N].send_interval
    integer    send interval
  baselines.[N].event_smn_topics.[N].duty_schedule_id
    integer    duty schedule id
  baselines.[N].event_smn_topics.[N].duty_schedule_name
    string    duty schedule name
  baselines.[N].event_smn_topics.[N].smn_config_id
    string    Robot id.
  baselines.[N].event_smn_topics.[N].smn_config_name
    string    Robot name.
  baselines.[N].sign_enable
    boolean    Is the baseline signature open.
  baselines.[N].period.[N].period_num
    integer    Cycle number.
  baselines.[N].period.[N].period_time
    string    The corresponding period of time.
  total
    integer    total.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "baselines": [
    {
      "alarm_enable": true,
      "baseline_alarm_enable": true,
      "buffer": 3600000,
      "create_time": 1770185528978,
      "domain_id": "61c2cde19d9c47cfb2123d4c8ec0d1e8",
      "domain_name": "ei_dlf_l00341563",
      "enable": true,
      "event_alarm": [],
      "event_smn_topics": [],
      "exp_hour": null,
      "exp_min": null,
      "hour_exp_detail": null,
      "hour_sla_detail": null,
      "id": "1317695290897940652",
      "instance_id": "undefined",
      "last_update_time": 1770185528978,
      "name": "11134dddd2",
      "owner_id": "7b71e498e75d44048c9a22dd3c54f978",
      "owner_name": "ei_dlf_l00341563",
      "period": [
        {
          "period_num": 1,
          "period_time": "00:59"
        }
      ],
      "priority": 3,
      "project_id": "62099355b894428e8916573ae635f1f9",
      "sign_enable": false,
      "sla_hour": 0,
      "sla_min": 59,
      "sla_task_ids": [
        "935334"
      ],
      "smn_topics": [
        {
          "duty_schedule_id": 2,
          "duty_schedule_name": "444",
          "max_send_times": 5,
          "name": null,
          "notify_method": "DUTY_SCHEDULE",
          "other_persons": null,
          "protocol": "[\"sms\",\"email\",\"callnotify\"]",
          "send_interval": 5,
          "smn_config_id": null,
          "smn_config_name": null,
          "urn": null
        }
      ],
      "type": "HOUR",
      "version": 1,
      "workspace_id": "62fbba734e634c5087656fc3ff7adf34"
    }
  ],
  "total": 40
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.21203",
  "error_msg": "The value of parameter [workspace_id] does not exist, please check again its value."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
