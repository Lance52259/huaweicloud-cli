# CreateSupplementdata

Create a supplementary data instance

- Service: DGC (DGC)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/supplementdata`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    workspace id
  --dependJobs.[N].approvers.[N].approverName
    optional    string    body    Name of approver
  --dependJobs.[N].basicConfig.agency
    optional    string    body    Name of job commission
  --dependJobs.[N].basicConfig.customFields
    optional    object    body    User defined attribute fields
  --dependJobs.[N].basicConfig.executeUser
    optional    string    body    Job Execution User
  --dependJobs.[N].basicConfig.instanceTimeout
    optional    integer    body    Instance timeout
  --dependJobs.[N].basicConfig.isIgnoreWaiting
    optional    integer    body    Does the instance timeout ignore the waiting time? The value range is 0 and 1. 0, indicates that the instance timeout does not ignore the waiting time. 1, indicates that the instance timeout ignores the waiting time
  --dependJobs.[N].basicConfig.owner
    optional    string    body    Job Responsible Person
  --dependJobs.[N].basicConfig.priority
    optional    integer    body    Execution priority.
  --dependJobs.[N].basicConfig.tags.[N]
    optional    array<string>    body    List of job labels
  --dependJobs.[N].basicConfig.taskPriority
    optional    integer    body    Job priority. The value ranges from 0 to 2. The default value is 0. 0 indicates a top priority, 1 indicates a medium priority, and 2 indicates a low priority.
  --dependJobs.[N].cleanOverdueDays
    optional    integer    body    Set the maximum timeout for job.
  --dependJobs.[N].cleanWaitingJob
    optional    string    body    Clear pending assignments.
  --dependJobs.[N].directory
    optional    string    body    The path of the assignment on the directory tree. When creating a job, if the path directory does not exist, a directory will be automatically created, such as/dir/a/, which defaults to the root directory/.
  --dependJobs.[N].emptyRunningJob
    optional    string    body    The values are 0 and 1, where 1 represents an empty run and 0 represents canceling the empty run. When this parameter is not set, it defaults to 0.
  --dependJobs.[N].lastUpdateUser
    optional    string    body    Last modifier of job
  --dependJobs.[N].logPath
    optional    string    body    The OBS path where the job operation log is stored.
  --dependJobs.[N].name
    optional    string    body    job name
  --dependJobs.[N].nodes.[N].conditions.[N].expression
    optional    string    body    EL expression, if the calculation result of EL expression is true, triggers the execution of this node
  --dependJobs.[N].nodes.[N].conditions.[N].preNodeName
    optional    string    body    The name of the previous node that this node depends on
  --dependJobs.[N].nodes.[N].cronTrigger.concurrent
    optional    integer    body    Number of concurrent calls
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.dependFailPolicy
    optional    string    body    Handling strategy for failed execution of dependent job tasks
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.dependPeriod
    optional    string    body    Dependency cycle
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.jobs.[N]
    optional    array<string>    body    The list of dependent job names must depend on existing jobs
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].dependOnLastNPeriodValue
    optional    integer    body    Dependent on N cycles
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].dependOnLastPeriod
    optional    boolean    body    Does it depend on the most recent cycle
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].dependType
    optional    string    body    The rules of dependence
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].jobName
    optional    string    body    jobName
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].workSpace
    optional    string    body    Workspace name
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].workSpaceId
    optional    string    body    Workspace Id
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].dependOnLastNPeriodValue
    optional    integer    body    Dependent on N cycles
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].dependOnLastPeriod
    optional    boolean    body    Does it depend on the most recent cycle
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].dependType
    optional    string    body    The rules of dependence
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].jobName
    optional    string    body    jobName
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].workSpace
    optional    string    body    Workspace name
  --dependJobs.[N].nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].workSpaceId
    optional    string    body    Workspace Id
  --dependJobs.[N].nodes.[N].cronTrigger.dependPrePeriod
    optional    boolean    body    Do you rely on the execution result of the task in the previous run cycle of this job
  --dependJobs.[N].nodes.[N].cronTrigger.endTime
    optional    string    body    The scheduling end time is represented using the ISO 8601 time representation method, in the format yyyy-MM-dd'T'HH: mm:ssZ， For example, the time represented by 2018-10-22T23:59:59+08 is 23:59:59 on October 22, 2018, in Zone 8, which is the Beijing time zone. If the end time is not configured, the job will continue to execute according to the scheduling cycle.
  --dependJobs.[N].nodes.[N].cronTrigger.expression
    optional    string    body    Cron expression
  --dependJobs.[N].nodes.[N].cronTrigger.expressionTimeZone
    optional    string    body    time zone
  --dependJobs.[N].nodes.[N].cronTrigger.period
    optional    string    body    Used to describe the interval time of operation, in the format of time+time unit. Need to correspond to the expression in the expression
  --dependJobs.[N].nodes.[N].cronTrigger.startTime
    optional    string    body    The scheduling start time is represented using the ISO 8601 time notation method, in the format yyyy-MM-dd'T'HH: mm:ssZ， For example, the time represented by 2018-10-22T23:59:59+08 is 23:59:59 on October 22, 2018, in Zone 8, which is the Beijing time zone.
  --dependJobs.[N].nodes.[N].eventTrigger.channel
    optional    string    body    DIS channel name
  --dependJobs.[N].nodes.[N].eventTrigger.concurrent
    optional    integer    body    Scheduling concurrency
  --dependJobs.[N].nodes.[N].eventTrigger.eventType
    optional    string    body    Event type
  --dependJobs.[N].nodes.[N].eventTrigger.failPolicy
    optional    string    body    Execution failure handling strategy
  --dependJobs.[N].nodes.[N].eventTrigger.readPolicy
    optional    string    body    Read strategy, LAST: Read from the last location, NEW - Read from the latest location, default to Last
  --dependJobs.[N].nodes.[N].execTimeOutRetry
    optional    string    body    Does the node timeout retry
  --dependJobs.[N].nodes.[N].failPolicy
    optional    string    body    Job Failure Strategy
  --dependJobs.[N].nodes.[N].location.x
    optional    string    body    Node's horizontal axis position on the job canvas
  --dependJobs.[N].nodes.[N].location.y
    optional    string    body    The vertical axis position of the node on the job canvas
  --dependJobs.[N].nodes.[N].maxExecutionTime
    optional    integer    body    Maximum execution time of nodes
  --dependJobs.[N].nodes.[N].name
    optional    string    body    The node name can only contain six characters: English letters, numbers, Chinese characters, dash, underline, and dot, and its length is less than or equal to 128 characters. Node names cannot be duplicated in the same assignment.
  --dependJobs.[N].nodes.[N].pollingInterval
    optional    integer    body    Time interval for polling node execution results
  --dependJobs.[N].nodes.[N].preNodeName.[N]
    optional    array<string>    body    List of previous node names that this node depends on
  --dependJobs.[N].nodes.[N].properties.[N].name
    optional    string    body    Attribute Name
  --dependJobs.[N].nodes.[N].properties.[N].value
    optional    string    body    Attribute value
  --dependJobs.[N].nodes.[N].retryInterval
    optional    integer    body    Failed retry interval
  --dependJobs.[N].nodes.[N].retryTimes
    optional    integer    body    Node failure retry times
  --dependJobs.[N].nodes.[N].type
    optional    string    body    node type
  --dependJobs.[N].params.[N].name
    optional    string    body    Parameter names can only contain English letters, numbers, dashes, and underscores.
  --dependJobs.[N].params.[N].type
    optional    string    body    Type
  --dependJobs.[N].params.[N].value
    optional    string    body    Parameter values
  --dependJobs.[N].processType
    optional    string    body    Job type, REAL_TIME, Real time processing, BATCH, batch processing
  --dependJobs.[N].schedule.cron.dependJobs.dependFailPolicy
    optional    string    body    Handling strategy for failed execution of dependent job tasks
  --dependJobs.[N].schedule.cron.dependJobs.dependPeriod
    optional    string    body    Dependency cycle
  --dependJobs.[N].schedule.cron.dependJobs.jobs.[N]
    optional    array<string>    body    The list of dependent job names must depend on existing jobs
  --dependJobs.[N].schedule.cron.dependJobs.otherWorkSpaceJobs.[N].dependOnLastNPeriodValue
    optional    integer    body    Dependent on N cycles
  --dependJobs.[N].schedule.cron.dependJobs.otherWorkSpaceJobs.[N].dependOnLastPeriod
    optional    boolean    body    Does it depend on the most recent cycle
  --dependJobs.[N].schedule.cron.dependJobs.otherWorkSpaceJobs.[N].dependType
    optional    string    body    The rules of dependence
  --dependJobs.[N].schedule.cron.dependJobs.otherWorkSpaceJobs.[N].jobName
    optional    string    body    jobName
  --dependJobs.[N].schedule.cron.dependJobs.otherWorkSpaceJobs.[N].workSpace
    optional    string    body    Workspace name
  --dependJobs.[N].schedule.cron.dependJobs.otherWorkSpaceJobs.[N].workSpaceId
    optional    string    body    Workspace Id
  --dependJobs.[N].schedule.cron.dependJobs.sameWorkSpaceJobs.[N].dependOnLastNPeriodValue
    optional    integer    body    Dependent on N cycles
  --dependJobs.[N].schedule.cron.dependJobs.sameWorkSpaceJobs.[N].dependOnLastPeriod
    optional    boolean    body    Does it depend on the most recent cycle
  --dependJobs.[N].schedule.cron.dependJobs.sameWorkSpaceJobs.[N].dependType
    optional    string    body    The rules of dependence
  --dependJobs.[N].schedule.cron.dependJobs.sameWorkSpaceJobs.[N].jobName
    optional    string    body    jobName
  --dependJobs.[N].schedule.cron.dependJobs.sameWorkSpaceJobs.[N].workSpace
    optional    string    body    Workspace name
  --dependJobs.[N].schedule.cron.dependJobs.sameWorkSpaceJobs.[N].workSpaceId
    optional    string    body    Workspace Id
  --dependJobs.[N].schedule.cron.dependPrePeriod
    optional    boolean    body    Do you rely on the execution result of the task in the previous run cycle of this job
  --dependJobs.[N].schedule.cron.endTime
    optional    string    body    The scheduling end time is represented using the ISO 8601 time representation method, in the format yyyy-MM-dd'T'HH: mm:ssZ， For example, the time represented by 2018-10-22T23:59:59+08 is 23:59:59 on October 22, 2018, in Zone 8, which is the Beijing time zone. If the end time is not configured, the job will continue to execute according to the scheduling cycle
  --dependJobs.[N].schedule.cron.expression
    optional    string    body    Cron expression in the format of "<seconds><minutes><hours><days><months><weeks>".
  --dependJobs.[N].schedule.cron.expressionTimeZone
    optional    string    body    The time zone information corresponding to the Cron expression, such as GMT+8
  --dependJobs.[N].schedule.cron.intervalType
    optional    string    body    Scheduling interval type：
    - minutes：minutes
    - hours：hours
    - days：days
    - weeks： weeks
    - months：months
    - seasons： seasons
    - years：years
  --dependJobs.[N].schedule.cron.startTime
    optional    string    body    The scheduling start time is represented using the ISO 8601 time notation method, in the format yyyy-MM-dd'T'HH: mm:ssZ， For example, the time represented by 2018-10-22T23:59:59+08 is 23:59:59 on October 22, 2018, in Zone 8, which is the Beijing time zone
  --dependJobs.[N].schedule.event.channel
    optional    string    body    DIS channel name
  --dependJobs.[N].schedule.event.concurrent
    optional    integer    body    Scheduling concurrency
  --dependJobs.[N].schedule.event.eventType
    optional    string    body    Event type
  --dependJobs.[N].schedule.event.failPolicy
    optional    string    body    Execution failure handling strategy
  --dependJobs.[N].schedule.event.readPolicy
    optional    string    body    Read strategy, LAST: Read from the last location, NEW - Read from the latest location, default to Last
  --dependJobs.[N].schedule.type
    optional    string    body    Scheduling type
    - EXECUTE_ONCE: The job runs immediately, only once.
    - CRON: The job is executed according to the specified frequency cycle.
    - EVENT: Execute based on event triggers.
  --dependJobs.[N].singleNodeJobFlag
    optional    boolean    body    Whether to select single task, default is false.
  --dependJobs.[N].singleNodeJobType
    optional    string    body    Single task type
  --dependJobs.[N].targetStatus
    optional    string    body    After turning on the approval switch, this field needs to be filled in. There are three target states for creating a job, SAVED, SUBMITTED, and PRODUCION, which respectively indicate that the job is in a saved state, a submitted state, and a production state after creation.
  --endDate
    optional    string    body    End time of data supplementation
  --force
    optional    string    body    Is it necessary to force data supplementation when there is currently a supplementary data instance running.
  --isDayGranularity
    optional    boolean    body    Should data be supplemented on a daily basis
  --is_stop_when_fail
    optional    boolean    body    Does the job stop when it fails
  --jobName
    optional    string    body    Job name for supplementing data dependencies
  --name
    optional    string    body    Supplement data name
  --parallel
    optional    integer    body    Number of parallel cycles
  --priority
    optional    integer    body    priority
  --reverseOrder
    optional    integer    body    Run in reverse chronological order
  --startDate
    optional    string    body    Start time of data supplementation
  --supplement_data_instance_time.days.[N]
    optional    array<string>    body    Discrete days
  --supplement_data_instance_time.time_of_day
    optional    string    body    Specify the time period of the day
  --supplement_data_run_time.day_of_month
    optional    string    body    Which days of each month can data be supplemented, such as the 1st and 3rd of each month, representing is 1, 3
  --supplement_data_run_time.day_of_week
    optional    string    body    The day of the week can be supplemented with data, such as every Monday and Wednesday from 10:15 to 11:30.
  --supplement_data_run_time.time_of_day
    optional    string    body    The daily time period for supplementary data, such as 10:15 to 23:30, represents 10:15-23:30
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DGC CreateSupplementdata --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DGC CreateSupplementdata --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dependJobs": [
      {
        "approvers": [
          {
            "approverName": "string"
          }
        ],
        "basicConfig": {
          "agency": "string",
          "customFields": {},
          "executeUser": "string",
          "instanceTimeout": 0,
          "isIgnoreWaiting": 0,
          "owner": "string",
          "priority": 0,
          "tags": [
            {}
          ],
          "taskPriority": 0
        },
        "cleanOverdueDays": 0,
        "cleanWaitingJob": "string",
        "directory": "string",
        "emptyRunningJob": "string",
        "lastUpdateUser": "string",
        "logPath": "string",
        "name": "string",
        "nodes": [
          {
            "conditions": [
              {
                "expression": "string",
                "preNodeName": "string"
              }
            ],
            "cronTrigger": {
              "concurrent": 0,
              "dependJobs": {
                "dependFailPolicy": "FAIL",
                "dependPeriod": "string",
                "jobs": [
                  {}
                ],
                "otherWorkSpaceJobs": [
                  {
                    "dependOnLastNPeriodValue": 0,
                    "dependOnLastPeriod": true,
                    "dependType": "string",
                    "jobName": "string",
                    "workSpace": "string",
                    "workSpaceId": "string"
                  }
                ],
                "sameWorkSpaceJobs": [
                  {
                    "dependOnLastNPeriodValue": 0,
                    "dependOnLastPeriod": true,
                    "dependType": "string",
                    "jobName": "string",
                    "workSpace": "string",
                    "workSpaceId": "string"
                  }
                ]
              },
              "dependPrePeriod": true,
              "endTime": "string",
              "expression": "string",
              "expressionTimeZone": "string",
              "period": "string",
              "startTime": "string"
            },
            "eventTrigger": {
              "channel": "string",
              "concurrent": 0,
              "eventType": "string",
              "failPolicy": "string",
              "readPolicy": "string"
            },
            "execTimeOutRetry": "string",
            "failPolicy": "FAIL",
            "location": {
              "x": "string",
              "y": "string"
            },
            "maxExecutionTime": 0,
            "name": "string",
            "pollingInterval": 0,
            "preNodeName": [
              {}
            ],
            "properties": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "retryInterval": 0,
            "retryTimes": 0,
            "type": "HiveSQL"
          }
        ],
        "params": [
          {
            "name": "string",
            "type": "procedure",
            "value": "string"
          }
        ],
        "processType": "BATCH",
        "schedule": {
          "cron": {
            "dependJobs": {
              "dependFailPolicy": "FAIL",
              "dependPeriod": "string",
              "jobs": [
                {}
              ],
              "otherWorkSpaceJobs": [
                {
                  "dependOnLastNPeriodValue": 0,
                  "dependOnLastPeriod": true,
                  "dependType": "string",
                  "jobName": "string",
                  "workSpace": "string",
                  "workSpaceId": "string"
                }
              ],
              "sameWorkSpaceJobs": [
                {
                  "dependOnLastNPeriodValue": 0,
                  "dependOnLastPeriod": true,
                  "dependType": "string",
                  "jobName": "string",
                  "workSpace": "string",
                  "workSpaceId": "string"
                }
              ]
            },
            "dependPrePeriod": true,
            "endTime": "string",
            "expression": "string",
            "expressionTimeZone": "string",
            "intervalType": "string",
            "startTime": "string"
          },
          "event": {
            "channel": "string",
            "concurrent": 0,
            "eventType": "string",
            "failPolicy": "string",
            "readPolicy": "string"
          },
          "type": "EXECUTE_ONCE"
        },
        "singleNodeJobFlag": true,
        "singleNodeJobType": "DliSQL",
        "targetStatus": "SAVED"
      }
    ],
    "endDate": "2023-09-05T23:59:59 +08",
    "force": true,
    "isDayGranularity": true,
    "is_stop_when_fail": true,
    "jobName": "job_0087",
    "name": "P_job_4230_20230905_1549471",
    "parallel": 1,
    "priority": 2,
    "reverseOrder": 0,
    "startDate": "2023-09-05T00:00:00 +08",
    "supplement_data_instance_time": {
      "days": [
        {}
      ],
      "time_of_day": "00:00-23:59"
    },
    "supplement_data_run_time": {
      "day_of_month": "string",
      "day_of_week": "string",
      "time_of_day": "01:03-02:00"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DGC CreateSupplementdata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "errorCode": "string",
  "errorMsg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
