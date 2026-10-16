# ListJobs

Querying the Job List

- Service: DLF (DLF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DLF ListJobs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    -
  jobs.[N].name
    string    -
  jobs.[N].nodes.[N].name
    string    -
  jobs.[N].nodes.[N].nodeType
    string    Node type
  jobs.[N].nodes.[N].location.x
    integer    -
  jobs.[N].nodes.[N].location.y
    integer    -
  jobs.[N].nodes.[N].preNodeNames
    string    Name of the previous node on which the current node depends
  jobs.[N].nodes.[N].condition.[N].preNodeName
    string    -
  jobs.[N].nodes.[N].condition.[N].expression
    string    -
  jobs.[N].nodes.[N].nodeProperties
    string    Node attributes
  jobs.[N].nodes.[N].pollingInterval
    integer    Interval at which node running results are checked
  jobs.[N].nodes.[N].maxExecutionTime
    integer    Maximum execution time of a node
  jobs.[N].nodes.[N].retryTimes
    integer    Number of retry times upon node failure
  jobs.[N].nodes.[N].retryInterval
    integer    Interval at which a retry is performed upon a failure
  jobs.[N].nodes.[N].failPolicy
    string    Job failure policy
  jobs.[N].nodes.[N].eventTrigger.eventType
    string    Event type
  jobs.[N].nodes.[N].eventTrigger.channel
    string    DIS stream name
  jobs.[N].nodes.[N].eventTrigger.failPolicy
    string    Execution failure policy
  jobs.[N].nodes.[N].eventTrigger.concurrent
    integer    Number of the concurrently scheduled jobs
  jobs.[N].nodes.[N].eventTrigger.readPolicy
    string    Read policy
  jobs.[N].nodes.[N].cronTrigger.startTime
    string    -
  jobs.[N].nodes.[N].cronTrigger.endTime
    string    -
  jobs.[N].nodes.[N].cronTrigger.expression
    string    Cron expression
  jobs.[N].nodes.[N].cronTrigger.dependPrePeriod
    boolean    Whether to depend on the execution result of the current job in the previous scheduling period
  jobs.[N].nodes.[N].cronTrigger.dependJobs.[N].jobs
    string    -
  jobs.[N].nodes.[N].cronTrigger.dependJobs.[N].dependPeriod
    string    -
  jobs.[N].nodes.[N].cronTrigger.dependJobs.[N].dependFailPolicy
    string    -
  jobs.[N].schedule.scheType
    string    -
  jobs.[N].schedule.cron.startTime
    string    -
  jobs.[N].schedule.cron.endTime
    string    -
  jobs.[N].schedule.cron.expression
    string    Cron expression
  jobs.[N].schedule.cron.dependPrePeriod
    boolean    Whether to depend on the execution result of the current job in the previous scheduling period
  jobs.[N].schedule.cron.dependJobs.[N].jobs
    string    -
  jobs.[N].schedule.cron.dependJobs.[N].dependPeriod
    string    -
  jobs.[N].schedule.cron.dependJobs.[N].dependFailPolicy
    string    -
  jobs.[N].schedule.event.eventType
    string    Event type
  jobs.[N].schedule.event.channel
    string    DIS stream name
  jobs.[N].schedule.event.failPolicy
    string    Execution failure policy
  jobs.[N].schedule.event.concurrent
    integer    Number of the concurrently scheduled jobs
  jobs.[N].schedule.event.readPolicy
    string    Read policy
  jobs.[N].params.[N].name
    string    -
  jobs.[N].params.[N].value
    string    -
  jobs.[N].params.[N].paramType
    string    -
  jobs.[N].directory
    string    -
  jobs.[N].jobType
    string    -
  jobs.[N].basicConfig.owner
    string    Job owner
  jobs.[N].basicConfig.priority
    integer    Execution priority.
  jobs.[N].basicConfig.taskPriority
    integer    Job priority. The value ranges from 0 to 2. The default value is 0. 0 indicates a top priority, 1 indicates a medium priority, and 2 indicates a low priority.
  jobs.[N].basicConfig.executeUser
    string    Job execution user
  jobs.[N].basicConfig.instanceTimeout
    integer    Instance timeout duration
  jobs.[N].basicConfig.customFields
    object    Custom fields
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
