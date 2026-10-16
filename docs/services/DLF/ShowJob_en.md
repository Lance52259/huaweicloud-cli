# ShowJob

Querying Job Details

- Service: DLF (DLF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/jobs/{{job_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_name
    required    string    path    Job name
```

## Examples

```bash
hcloud DLF ShowJob --cli-profile=profileName --project_id=value --job_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    -
  nodes.[N].name
    string    -
  nodes.[N].nodeType
    string    Node type
  nodes.[N].location.x
    integer    -
  nodes.[N].location.y
    integer    -
  nodes.[N].preNodeNames
    string    Name of the previous node on which the current node depends
  nodes.[N].condition.[N].preNodeName
    string    -
  nodes.[N].condition.[N].expression
    string    -
  nodes.[N].nodeProperties
    string    Node attributes
  nodes.[N].pollingInterval
    integer    Interval at which node running results are checked
  nodes.[N].maxExecutionTime
    integer    Maximum execution time of a node
  nodes.[N].retryTimes
    integer    Number of retry times upon node failure
  nodes.[N].retryInterval
    integer    Interval at which a retry is performed upon a failure
  nodes.[N].failPolicy
    string    Job failure policy
  nodes.[N].eventTrigger.eventType
    string    Event type
  nodes.[N].eventTrigger.channel
    string    DIS stream name
  nodes.[N].eventTrigger.failPolicy
    string    Execution failure policy
  nodes.[N].eventTrigger.concurrent
    integer    Number of the concurrently scheduled jobs
  nodes.[N].eventTrigger.readPolicy
    string    Read policy
  nodes.[N].cronTrigger.startTime
    string    -
  nodes.[N].cronTrigger.endTime
    string    -
  nodes.[N].cronTrigger.expression
    string    Cron expression
  nodes.[N].cronTrigger.dependPrePeriod
    boolean    Whether to depend on the execution result of the current job in the previous scheduling period
  nodes.[N].cronTrigger.dependJobs.[N].jobs
    string    -
  nodes.[N].cronTrigger.dependJobs.[N].dependPeriod
    string    -
  nodes.[N].cronTrigger.dependJobs.[N].dependFailPolicy
    string    -
  schedule.scheType
    string    -
  schedule.cron.startTime
    string    -
  schedule.cron.endTime
    string    -
  schedule.cron.expression
    string    Cron expression
  schedule.cron.dependPrePeriod
    boolean    Whether to depend on the execution result of the current job in the previous scheduling period
  schedule.cron.dependJobs.[N].jobs
    string    -
  schedule.cron.dependJobs.[N].dependPeriod
    string    -
  schedule.cron.dependJobs.[N].dependFailPolicy
    string    -
  schedule.event.eventType
    string    Event type
  schedule.event.channel
    string    DIS stream name
  schedule.event.failPolicy
    string    Execution failure policy
  schedule.event.concurrent
    integer    Number of the concurrently scheduled jobs
  schedule.event.readPolicy
    string    Read policy
  params.[N].name
    string    -
  params.[N].value
    string    -
  params.[N].paramType
    string    -
  directory
    string    -
  jobType
    string    -
  basicConfig.owner
    string    Job owner
  basicConfig.priority
    integer    Execution priority.
  basicConfig.taskPriority
    integer    Job priority. The value ranges from 0 to 2. The default value is 0. 0 indicates a top priority, 1 indicates a medium priority, and 2 indicates a low priority.
  basicConfig.executeUser
    string    Job execution user
  basicConfig.instanceTimeout
    integer    Instance timeout duration
  basicConfig.customFields
    object    Custom fields
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
