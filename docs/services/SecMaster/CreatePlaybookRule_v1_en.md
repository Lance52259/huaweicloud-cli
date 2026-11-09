# CreatePlaybookRule

This API is used to create a playbook rule.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/versions/{{version_id}}/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_id
    required    string    path    Playbook version ID.
  --workspace_id
    required    string    path    Workspace ID.
  --rule.conditions.[N].data.[N]
    optional    array<string>    body    Condition expression data.
  --rule.conditions.[N].detail
    optional    string    body    Condition details.
  --rule.conditions.[N].name
    optional    string    body    Condition name.
  --rule.cron
    optional    string    body    Cron expression (scheduled task). This parameter is mandatory for timer-triggered playbooks.
  --rule.end_time
    optional    string    body    End time of a scheduled task. This parameter is mandatory for timer-triggered playbooks.
  --rule.end_type
    optional    string    body    **Definition**
    Playbook execution end type.
    - **FOREVER**: executed forever.
    - **CUSTOM**: ended at a custom time.
    
    **Constraints**
    This parameter is mandatory for timer-triggered playbooks.
    **Range**
    - FOREVER
    - CUSTOM
    
    **Default Value**
    None.
  --rule.execution_type
    optional    string    body    **Definition**
    Execution queue type.
    - **PARALLEL**: The new task is executed concurrently with the previous task.
    - **SERIAL_WAIT**: No new task is initiated.
    
    **Constraints**
    This parameter is mandatory for timer-triggered playbooks.
    **Range**
    - PARALLEL
    - SERIAL_WAIT
    
    **Default Value**
    None.
  --rule.expression_type
    optional    string    body    **Definition**
    Expression type.
    - **common**: common expression
    
    **Constraints**
    This parameter is mandatory for event-triggered playbooks.
    **Range**
    - common
    
    **Default Value**
    common
  --rule.logics.[N]
    optional    array<string>    body    Expression type. The default value is **common**. This parameter is mandatory for event-triggered playbooks.
  --rule.only_once
    optional    boolean    body    Whether to execute it only once. This parameter is mandatory for timer-triggered playbooks.
  --rule.repeat_range
    optional    string    body    Execution time: 2021-01-30T23:00:00Z+0800. This parameter is mandatory for timer-triggered playbooks.
  --rule.schedule_type
    optional    string    body    **Definition**
    Scheduled repetition type (second; hour; day; week).
    - **second**
    - **hour**
    - **day**
    - **week**
    
    **Constraints**
    This parameter is mandatory for timer-triggered playbooks.
    **Range**
    - second
    - hour
    - day
    - week
    
    **Default Value**
    None.
  --rule.start_time
    optional    string    body    Scheduled start time. This parameter is mandatory for timer-triggered playbooks.
  --rule.start_type
    optional    string    body    **Definition**
    Playbook execution start type.
    - **IMMEDIATELY**: executed immediately after creation.
    - **CUSTOM**: executed at a custom time.
    
    **Constraints**
    This parameter is mandatory for timer-triggered playbooks.
    **Range**
    - IMMEDIATELY
    - CUSTOM
    
    **Default Value**
    None.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreatePlaybookRule/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreatePlaybookRule/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "rule": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "detail": "Funcion : XXX",
          "name": "logic1"
        }
      ],
      "cron": "*/5 * * * * ?",
      "end_time": "2021-01-30T23:00:00Z+0800",
      "end_type": "FOREVER",
      "execution_type": "PARALLEL",
      "expression_type": "common",
      "logics": [
        {}
      ],
      "only_once": false,
      "repeat_range": "2021-01-30T23:00:00Z+0800~2021-01-30T23:00:00Z+0800",
      "schedule_type": "second",
      "start_time": "2021-01-30T23:00:00Z+0800",
      "start_type": "IMMEDIATELY"
    }
  },
  "path": {
    "project_id": "value",
    "version_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreatePlaybookRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  data.id
    string    Rule ID.
  data.project_id
    string    Project ID.
  data.rule
    string    Trigger rules.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 0,
  "data": {
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "rule": "{\"expression_type\":\"common\",\"conditions\":[{\"name\":\"condition_0\",\"data\":[\"ref_order_id\",\"==\",\"123\"],\"detail\":\"123\"}],\"logics\":[\"condition_0\"]}"
  },
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
