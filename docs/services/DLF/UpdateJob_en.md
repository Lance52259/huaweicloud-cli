# UpdateJob

Modifying a Job

- Service: DLF (DLF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/jobs/{{job_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_name
    required    string    path    Job name
  --basicConfig.customFields
    optional    object    body    Custom fields
  --basicConfig.executeUser
    optional    string    body    Job execution user
  --basicConfig.instanceTimeout
    optional    integer    body    Instance timeout duration
  --basicConfig.owner
    optional    string    body    Job owner
  --basicConfig.priority
    optional    integer    body    Execution priority.
  --basicConfig.taskPriority
    optional    integer    body    Job priority. The value ranges from 0 to 2. The default value is 0. 0 indicates a top priority, 1 indicates a medium priority, and 2 indicates a low priority.
  --directory
    optional    string    body    -
  --jobType
    optional    string    body    -
  --name
    optional    string    body    -
  --nodes.[N].condition.[N].expression
    optional    string    body    -
  --nodes.[N].condition.[N].preNodeName
    optional    string    body    -
  --nodes.[N].cronTrigger.dependJobs.[N].dependFailPolicy
    optional    string    body    -
  --nodes.[N].cronTrigger.dependJobs.[N].dependPeriod
    optional    string    body    -
  --nodes.[N].cronTrigger.dependJobs.[N].jobs
    optional    string    body    -
  --nodes.[N].cronTrigger.dependPrePeriod
    optional    boolean    body    Whether to depend on the execution result of the current job in the previous scheduling period
  --nodes.[N].cronTrigger.endTime
    optional    string    body    -
  --nodes.[N].cronTrigger.expression
    optional    string    body    Cron expression
  --nodes.[N].cronTrigger.startTime
    optional    string    body    -
  --nodes.[N].eventTrigger.channel
    optional    string    body    DIS stream name
  --nodes.[N].eventTrigger.concurrent
    optional    integer    body    Number of the concurrently scheduled jobs
  --nodes.[N].eventTrigger.eventType
    optional    string    body    Event type
  --nodes.[N].eventTrigger.failPolicy
    optional    string    body    Execution failure policy
  --nodes.[N].eventTrigger.readPolicy
    optional    string    body    Read policy
  --nodes.[N].failPolicy
    optional    string    body    Job failure policy
  --nodes.[N].location.x
    optional    integer    body    -
  --nodes.[N].location.y
    optional    integer    body    -
  --nodes.[N].maxExecutionTime
    optional    integer    body    Maximum execution time of a node
  --nodes.[N].name
    optional    string    body    -
  --nodes.[N].nodeProperties
    optional    string    body    Node attributes
  --nodes.[N].nodeType
    optional    string    body    Node type
  --nodes.[N].pollingInterval
    optional    integer    body    Interval at which node running results are checked
  --nodes.[N].preNodeNames
    optional    string    body    Name of the previous node on which the current node depends
  --nodes.[N].retryInterval
    optional    integer    body    Interval at which a retry is performed upon a failure
  --nodes.[N].retryTimes
    optional    integer    body    Number of retry times upon node failure
  --params.[N].name
    optional    string    body    -
  --params.[N].paramType
    optional    string    body    -
  --params.[N].value
    optional    string    body    -
  --schedule.cron.dependJobs.[N].dependFailPolicy
    optional    string    body    -
  --schedule.cron.dependJobs.[N].dependPeriod
    optional    string    body    -
  --schedule.cron.dependJobs.[N].jobs
    optional    string    body    -
  --schedule.cron.dependPrePeriod
    optional    boolean    body    Whether to depend on the execution result of the current job in the previous scheduling period
  --schedule.cron.endTime
    optional    string    body    -
  --schedule.cron.expression
    optional    string    body    Cron expression
  --schedule.cron.startTime
    optional    string    body    -
  --schedule.event.channel
    optional    string    body    DIS stream name
  --schedule.event.concurrent
    optional    integer    body    Number of the concurrently scheduled jobs
  --schedule.event.eventType
    optional    string    body    Event type
  --schedule.event.failPolicy
    optional    string    body    Execution failure policy
  --schedule.event.readPolicy
    optional    string    body    Read policy
  --schedule.scheType
    optional    string    body    -
```

## Examples

1. Run `hcloud DLF UpdateJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLF UpdateJob --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "basicConfig": {
      "customFields": "value",
      "executeUser": "value",
      "instanceTimeout": 1,
      "owner": "value",
      "priority": 1,
      "taskPriority": 1
    },
    "directory": "value",
    "jobType": "value",
    "name": "value",
    "nodes": [
      {
        "condition": [
          {
            "expression": "value",
            "preNodeName": "value"
          }
        ],
        "cronTrigger": {
          "dependJobs": [
            {
              "dependFailPolicy": "value",
              "dependPeriod": "value",
              "jobs": "value"
            }
          ],
          "dependPrePeriod": true,
          "endTime": "value",
          "expression": "value",
          "startTime": "value"
        },
        "eventTrigger": {
          "channel": "value",
          "concurrent": 1,
          "eventType": "value",
          "failPolicy": "value",
          "readPolicy": "value"
        },
        "failPolicy": "value",
        "location": {
          "x": 1,
          "y": 1
        },
        "maxExecutionTime": 1,
        "name": "value",
        "nodeProperties": "value",
        "nodeType": "value",
        "pollingInterval": 1,
        "preNodeNames": "value",
        "retryInterval": 1,
        "retryTimes": 1
      }
    ],
    "params": [
      {
        "name": "value",
        "paramType": "value",
        "value": "value"
      }
    ],
    "schedule": {
      "cron": {
        "dependJobs": [
          {
            "dependFailPolicy": "value",
            "dependPeriod": "value",
            "jobs": "value"
          }
        ],
        "dependPrePeriod": true,
        "endTime": "value",
        "expression": "value",
        "startTime": "value"
      },
      "event": {
        "channel": "value",
        "concurrent": 1,
        "eventType": "value",
        "failPolicy": "value",
        "readPolicy": "value"
      },
      "scheType": "value"
    }
  },
  "path": {
    "job_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DLF UpdateJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
