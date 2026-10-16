# ShowEngineJob

This API is used to query details about a microservice engine job.

- Service: CSE (CSE)
- API Version: v1
- Request: `GET /v2/{{project_id}}/enginemgr/engines/{{engine_id}}/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID. Default enterprise project: default. Default ID: 0.
  --engine_id
    required    string    path    ID of a microservice engine.
  --job_id
    required    string    path    Job ID.
```

## Examples

```bash
hcloud CSE ShowEngineJob --cli-profile=profileName --project_id=value --engine_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Job ID.
  engineId
    string    ID of the engine to which a job belongs.
  type
    string    Job type.
  description
    string    Job description.
  status
    string    Job status.
  scheduling
    integer    Whether a job is being executed. 0: no; 1: yes.
  createUser
    string    Job creator.
  startTime
    integer    Job start time.
  endTime
    integer    Job end time.
  context
    string    Job execution context.
  tasks.[N].taskName
    string    Phase name.
  tasks.[N].taskNames.[N]
    array<string>    List of procedures contained in the current phase.
  tasks.[N].status
    string    Status of a phase.
  tasks.[N].startTime
    integer    Start time of a phase.
  tasks.[N].endTime
    integer    End time of a phase.
  tasks.[N].taskExecutorBrief.duration
    integer    Sub-job duration.
  tasks.[N].taskExecutorBrief.description
    string    Sub-job description.
  tasks.[N].tasks.[N].jobId
    integer    ID of the job to which the sub-job belongs.
  tasks.[N].tasks.[N].id
    integer    Sub-job ID, which is in UUID format.
  tasks.[N].tasks.[N].type
    string    Sub-job type.
  tasks.[N].tasks.[N].assigned
    string    Executor of a sub-job.
  tasks.[N].tasks.[N].taskName
    string    Sub-job name.
  tasks.[N].tasks.[N].engineName
    string    Name of the engine to which the sub-job belongs.
  tasks.[N].tasks.[N].taskOrder
    integer    Sequence in which sub-jobs are executed, in ascending order.
  tasks.[N].tasks.[N].status
    string    Sub-job status.
  tasks.[N].tasks.[N].startTime
    integer    Start time of a sub-job.
  tasks.[N].tasks.[N].endTime
    integer    End time of a sub-job.
  tasks.[N].tasks.[N].createTime
    integer    Creation time of a sub-job.
  tasks.[N].tasks.[N].updateTime
    integer    Update time of a sub-job.
  tasks.[N].tasks.[N].timeout
    integer    Whether a sub-job times out.
  tasks.[N].tasks.[N].log
    string    Sub-job details, which are auxiliary information generated during the execution.
  tasks.[N].tasks.[N].output
    string    Sub-job output information.
  tasks.[N].tasks.[N].taskExecutorBrief.duration
    integer    Sub-job duration.
  tasks.[N].tasks.[N].taskExecutorBrief.description
    string    Sub-job description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "context": "string",
  "createUser": "test",
  "description": "",
  "endTime": 1636540460230,
  "engineId": "ad76972c-a743-4770-859c-c98a680f4d98",
  "id": 12339,
  "scheduling": 0,
  "startTime": 1636540095901,
  "status": "Finished",
  "tasks": [
    {
      "endTime": 1636540110215,
      "startTime": 1636540100216,
      "status": "Finished",
      "taskExecutorBrief": {
        "description": "资源准备",
        "duration": 6000
      },
      "taskName": "resourcePrepare",
      "taskNames": [
        "TenantTaskExecutor"
      ],
      "tasks": [
        {
          "assigned": "string",
          "createTime": 1636540095910,
          "endTime": 1636540110215,
          "engineName": "test",
          "id": 89117,
          "jobId": 12339,
          "log": "string",
          "output": "{}",
          "startTime": 1636540100216,
          "status": "Init",
          "taskName": "TenantTaskExecutor",
          "taskOrder": 0,
          "taskexEcutorBrief": {
            "description": "租户处理",
            "duration": 6000
          },
          "timeout": -1,
          "type": "Create",
          "updateTime": 1636540110230
        }
      ]
    }
  ],
  "type": "Create"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
