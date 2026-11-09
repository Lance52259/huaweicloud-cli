# CreateFactoryJob

Create Job

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/factory/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --name
    required    string    body    Job name, which can contain only letters, digits, Chinese characters, hyphens (-), underscores (_), and periods (.). The job name must be unique.
  --nodes.[N].location.x
    required    string    body    Horizontal axis position of a node on the job canvas
  --nodes.[N].location.y
    required    string    body    Vertical axis position of a node on the job canvas
  --nodes.[N].name
    required    string    body    Node name, which can contain only letters, digits, hyphens (-), underscores (_), and periods (.). Node names in a job must be unique.
  --nodes.[N].type
    required    string    body    Node Type：
    - HiveSQL：Run the HiveSQL script
    - SparkSQL：Run the SparkSQL script
    - DWSSQL：Run the DWSSQL script
    - DLISQL：Run the DLISQL script
    - RDSSQL：Run the RDSSQL script
    - Shell：Run the Shell script
    - Python：Run the Python script
    - DISTransferTask：Creating a DISTransferTask
    - CDMJob：Executing CDM job
    - OBSManager：Perform OBS-related operations
    - Dummy：Virtual node
    - RESTAPI：Executing Rest API invoking
    - DLISpark：Executing CDM job
    - SMN：Executing SMN notifications
    - MRSSpark：Executing MRS Spark job
    - MapReduce：Executing MapReduce job
    - MRSFlink：Executing the Flink job of the MRS service
    - MRSHetuEngine: Executing the HetuEngine job of the MRS service
  --process_type
    required    string    body    Job Type:
     - REAL_TIME: real-time processing
     - BATCH: batch processing
  --schedule.type
    required    string    body    Scheduling Type
    - EXECUTE_ONCE: The job runs immediately, only once.
    - CRON: Jobs are periodically executed at a specified frequency.
    - EVENT: The execution is triggered based on the event.
  --approvers.[N].approver_name
    optional    string    body    Approver name
  --basic_config.custom_fields
    optional    object    body    User-defined attribute field
  --basic_config.execute_user
    optional    string    body    Job execution user, which must exist.
  --basic_config.instance_timeout
    optional    integer    body    Instance timeout interval, in minutes.
  --basic_config.owner
    optional    string    body    Job owner
  --basic_config.priority
    optional    integer    body    Execution priority.
  --basic_config.task_priority
    optional    integer    body    Job priority. The value ranges from 0 to 2. The default value is 0. 0 indicates a top priority, 1 indicates a medium priority, and 2 indicates a low priority.
  --create_user
    optional    string    body    Creation user
  --directory
    optional    string    body    Directory path
  --last_update_user
    optional    string    body    Job last modified by
  --log_path
    optional    string    body    Log path
  --nodes.[N].conditions.[N].expression
    optional    string    body    EL expression. If the calculation result of the EL expression is true, the node is executed.
  --nodes.[N].conditions.[N].pre_node_name
    optional    string    body    Name of the previous node on which the current node depends
  --nodes.[N].cron_trigger.depend_jobs.[N].depend_fail_policy
    optional    string    body    Policy for Handling Task Execution Failures Dependent on Jobs:
    - FAIL：Stop the job and set the job to the failed state.
    - IGNORE：Continue the job.
    - SUSPEND：Suspend the job.
  --nodes.[N].cron_trigger.depend_jobs.[N].depend_period
    optional    string    body    Dependency period：
    - SAME_PERIOD：This parameter depends on the execution result of a task in the same period of the dependent job.
    - PRE_PERIOD：Execution result of the task in the previous period that depends on the job.
  --nodes.[N].cron_trigger.depend_jobs.[N].jobs.[N]
    optional    array<string>    body    Indicates the name of the dependent job.
  --nodes.[N].cron_trigger.depend_pre_period
    optional    boolean    body    Whether to depend on the execution result of the previous periodic task of the job.
  --nodes.[N].cron_trigger.end_time
    optional    string    body    Indicates the scheduling end time. The time format is yyyy-MM-dd'T'HH:mm:ssZ. For example, 2018-10-22T23:59:59+08 indicates that the time is 23:59:59 on October 22, 2018, which is in the positive 8 zone, that is, the Beijing time zone. If the end time is not configured, the job is executed based on the scheduling period.
  --nodes.[N].cron_trigger.expression
    optional    string    body    Cron expression, in the format of "<second><minute><hour><day><month><week>"
  --nodes.[N].cron_trigger.expression_time_zone
    optional    string    body    Time zone corresponding to the Cron expression, for example, GMT+8. Default value: Use the time zone of the DataArts Studio server.
  --nodes.[N].cron_trigger.period
    optional    string    body    Indicates the running interval. The value is in the format of time + time unit. The value must correspond to the expression in expression.
  --nodes.[N].cron_trigger.start_time
    optional    string    body    Scheduling start time, in the format yyyy-MM-dd'T'HH:mm:ssZ, which is expressed in the ISO 8601 format. For example, 2018-10-22T23:59:59+08 indicates that the time is 23:59:59 on October 22, 2018, which is in the positive 8 zone, that is, Beijing.
  --nodes.[N].event_trigger.channel
    optional    string    body    Specifies the name of a DIS stream. Log in to the DIS management console to obtain the stream name. Click Data Ingestion Service and choose Streams from the navigation pane. The channel management page lists the channels owned by the user.
  --nodes.[N].event_trigger.concurrent
    optional    integer    body    Number of concurrent scheduling requests
  --nodes.[N].event_trigger.event_type
    optional    string    body    event type。
    - KAFKA: Select the corresponding connection name and topic. When a new Kafka message is received, the job is triggered to run once.
    - DIS: Currently, only newly reported data events of DIS streams can be listened. Each time a piece of data is reported, a job is triggered to run.
    - OBS: Select the OBS path to be listened on. If new files exist in the path, scheduling is triggered. Path name of the new file, which can be referenced by the Job.trigger.obsNewFiles variable. Prerequisites: DIS notification has been configured for the OBS path.
  --nodes.[N].event_trigger.fail_policy
    optional    string    body    Execute the failure handling policy
    - SUSPEND: Suspended
    - IGNORE：Ignore the failure and read the next event
  --nodes.[N].event_trigger.read_policy
    optional    string    body    Read policy
    - LAST: Read from last position
    - NEW：Read from the latest location
  --nodes.[N].exec_time_out_retry
    optional    string    body    Indicates whether the node times out and retries
  --nodes.[N].fail_policy
    optional    string    body    Job Failure Policy:
    - FAIL：Terminate the current job execution plan
    - IGNORE：Continue to the next node
    - SUSPEND：Suspend the current job execution plan
    - FAIL_CHILD： Terminate the execution plan of subsequent nodes
  --nodes.[N].max_execution_time
    optional    integer    body    Maximum execution time of a node. If the execution of a node is not complete within the maximum execution time, the node is set to the failed state. Unit: minute.
  --nodes.[N].polling_interval
    optional    integer    body    Interval for polling node execution results. Unit: second.
  --nodes.[N].pre_node_names.[N]
    optional    array<string>    body    Node name
  --nodes.[N].properties.[N].name
    optional    string    body    Attribute name.
    1.SQL: HiveSQL, SparkSQL, DWSSQL, DLISQL, and RDSSQL:
      The options are as follows:
        scriptName, script name
        database, database name
        connectionName, connection name
        scriptArgs, script parameter in the format of key or value. Multiple parameters are separated by \n, for example, key1=value1\nkey2=value2.
    2.Host: Shell Python
      The options are as follows:
        scriptName: script name
        connectionName: connection name
        arguments: script parameter in the format of key or value. Multiple parameters are separated by \n, for example, key1=value1\nkey2=value2.
    3.CDMJob
      The options are as follows:
        clusterName，cluster name
        jobName，job name
    4.DISTransferTask
      The options are as follows:
        streamName，DIS stream name
        destinationType，dump target
        duplicatePolicy，policy for processing duplicate names of dump tasks
        configuration，dump configuration
    5.OBSManager
      The options are as follows:
        action，action type
        path，OBS path
    6.RESTAPI
      The options are as follows:
        url，URL address
        method，HTTP method
        headers, HTTP header. Each header is in the format of < header name > = < value >. Multiple headers are separated by newline characters.
        body, message body
    7.SMN
      The options are as follows:
        topic，SMN topic URN
        subject，message subject, which is used as the subject of an email sent to a subscriber.
        messageType, message type
        message, message sent
    8.MRSSpark、MapReduce
      The options are as follows:
        clusterName，cluster name
        jobName，job name
        resourcePath，OBS resource path of the user-defined JAR package
        parameters， user-defined parameters in the JAR package; For a customized JAR package, you can enter and replace parameters here.
        input，input path
        output，output path
        programParameter，running program parameters; Multiple key:values are allowed. Multiple parameters must be separated by vertical bars (|).
    9.DLISpark
      The options are as follows:
        clusterName，cluster name
        jobName，job name
        resourceType，DLI job running resource type
        sparkConfig，Spark job running parameters
        jobClass，main class name. The main class name cannot be empty when the application type is '.jar'.
        jarArgs，main class entry parameter
        resourcePath，JAR package resource path
    10.MRSFlink
      The options are as follows:
        clusterName，cluster name
        jobName，job name
        flinkJobType，flink job type; FLink SQL job or Flink JAR job.
        flinkJobProcessType，flink job processing mode; Batch mode or stream mode.
        scriptName，script name; SQL script associated with Flink SQL.
        resourcePath，JAR package resource path.
        input，input path
        output，output path
        programParameter，running program parameters; Multiple key:values are allowed. Multiple parameters must be separated by vertical bars (|).
    11.MRS HetuEngine
      The options are as follows:
        clusterName，cluster name
        jobName，job name
        statementOrScript，script type; SQL statements or associated SQL scripts
        statement，user-defined SQL content.
        scriptName，Select the associated SQL script.
        Data Warehouse，which specifies the data connection required by the HetuEngine service.
        Schema，indicates the name of the schema of the data source to be accessed by the HetuEngine service.
        Database，name of the data source database to be accessed by the HetuEngine service.
        Queue，indicates the name of the resource queue required by the HetuEngine service.
  --nodes.[N].properties.[N].value
    optional    string    body    attribute value
  --nodes.[N].retry_interval
    optional    integer    body    Interval for retry upon failure. Unit: second.
  --nodes.[N].retry_times
    optional    integer    body    Number of retry times when a node fails. The value 0 indicates no retry.
  --owner
    optional    string    body    Owner
  --params.[N].name
    optional    string    body    Parameter name, which can contain only letters, digits, hyphens (-), and underscores (_).
  --params.[N].type
    optional    string    body    Parameter Type:
      - variable: variable
      - constants: constants
  --params.[N].value
    optional    string    body    Parameter value
  --priority
    optional    string    body    Priority
  --schedule.cron.depend_jobs.[N].depend_fail_policy
    optional    string    body    Policy for Handling Task Execution Failures Dependent on Jobs:
    - FAIL：Stop the job and set the job to the failed state.
    - IGNORE：Continue the job.
    - SUSPEND：Suspend the job.
  --schedule.cron.depend_jobs.[N].depend_period
    optional    string    body    Dependency period：
    - SAME_PERIOD：This parameter depends on the execution result of a task in the same period of the dependent job.
    - PRE_PERIOD：Execution result of the task in the previous period that depends on the job.
  --schedule.cron.depend_jobs.[N].jobs.[N]
    optional    array<string>    body    Indicates the name of the dependent job.
  --schedule.cron.depend_pre_period
    optional    boolean    body    Whether to depend on the execution result of the previous periodic task of the job.
  --schedule.cron.end_time
    optional    string    body    Indicates the scheduling end time. The time format is yyyy-MM-dd'T'HH:mm:ssZ. For example, 2018-10-22T23:59:59+08 indicates that the time is 23:59:59 on October 22, 2018, which is in the positive 8 zone, that is, the Beijing time zone. If the end time is not configured, the job is executed based on the scheduling period.
  --schedule.cron.expression
    optional    string    body    Cron expression, in the format of "<second><minute><hour><day><month><week>"
  --schedule.cron.expression_time_zone
    optional    string    body    Time zone corresponding to the Cron expression, for example, GMT+8. Default value: Use the time zone of the DataArts Studio server.
  --schedule.cron.period
    optional    string    body    Indicates the running interval. The value is in the format of time + time unit. The value must correspond to the expression in expression.
  --schedule.cron.start_time
    optional    string    body    Scheduling start time, in the format yyyy-MM-dd'T'HH:mm:ssZ, which is expressed in the ISO 8601 format. For example, 2018-10-22T23:59:59+08 indicates that the time is 23:59:59 on October 22, 2018, which is in the positive 8 zone, that is, Beijing.
  --schedule.event.channel
    optional    string    body    Specifies the name of a DIS stream. Log in to the DIS management console to obtain the stream name. Click Data Ingestion Service and choose Streams from the navigation pane. The channel management page lists the channels owned by the user.
  --schedule.event.concurrent
    optional    integer    body    Number of concurrent scheduling requests
  --schedule.event.event_type
    optional    string    body    event type。
    - KAFKA: Select the corresponding connection name and topic. When a new Kafka message is received, the job is triggered to run once.
    - DIS: Currently, only newly reported data events of DIS streams can be listened. Each time a piece of data is reported, a job is triggered to run.
    - OBS: Select the OBS path to be listened on. If new files exist in the path, scheduling is triggered. Path name of the new file, which can be referenced by the Job.trigger.obsNewFiles variable. Prerequisites: DIS notification has been configured for the OBS path.
  --schedule.event.fail_policy
    optional    string    body    Execute the failure handling policy
    - SUSPEND: Suspended
    - IGNORE：Ignore the failure and read the next event
  --schedule.event.read_policy
    optional    string    body    Read policy
    - LAST: Read from last position
    - NEW：Read from the latest location
  --single_node_job_flag
    optional    boolean    body    Indicates whether to select a single task. The default value is false
  --single_node_job_type
    optional    string    body    Single node job type
  --target_status
    optional    string    body    This field is mandatory after the review function is enabled. Indicates the target status of a job.
     - SAVED: Saved state: indicates that the job can only be saved but cannot be scheduled and run. The job can be run only after being submitted and approved.
     - SUBMITTED: Submitted: The job is automatically submitted after being saved and can be executed only after being approved.
     - PRODUCTION: Production state: indicates that the job can be directly executed after being created without being approved. Note: Only the workspace administrator can create jobs in the production state.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateFactoryJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateFactoryJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "approvers": [
      {
        "approver_name": "string"
      }
    ],
    "basic_config": {
      "custom_fields": {},
      "execute_user": "string",
      "instance_timeout": 0,
      "owner": "string",
      "priority": 0,
      "task_priority": 0
    },
    "create_user": "string",
    "directory": "string",
    "last_update_user": "string",
    "log_path": "string",
    "name": "string",
    "nodes": [
      {
        "conditions": [
          {
            "expression": "string",
            "pre_node_name": "string"
          }
        ],
        "cron_trigger": {
          "depend_jobs": [
            {
              "depend_fail_policy": "FAIL",
              "depend_period": "SAME_PERIOD",
              "jobs": [
                {}
              ]
            }
          ],
          "depend_pre_period": true,
          "end_time": "string",
          "expression": "0 0 0-23/1 * * ?",
          "expression_time_zone": "GMT+8",
          "period": "1 hours",
          "start_time": "2022-10-22T23:59:59+08"
        },
        "event_trigger": {
          "channel": "string",
          "concurrent": 0,
          "event_type": "KAFKA",
          "fail_policy": "SUSPEND",
          "read_policy": "LAST"
        },
        "exec_time_out_retry": "string",
        "fail_policy": "FAIL",
        "location": {
          "x": "string",
          "y": "string"
        },
        "max_execution_time": 0,
        "name": "string",
        "polling_interval": 0,
        "pre_node_names": [
          {}
        ],
        "properties": [
          {
            "name": "string",
            "value": "string"
          }
        ],
        "retry_interval": 0,
        "retry_times": 0,
        "type": "HiveSQL"
      }
    ],
    "owner": "string",
    "params": [
      {
        "name": "string",
        "type": "variable",
        "value": "string"
      }
    ],
    "priority": "string",
    "process_type": "BATCH",
    "schedule": {
      "cron": {
        "depend_jobs": [
          {
            "depend_fail_policy": "FAIL",
            "depend_period": "SAME_PERIOD",
            "jobs": [
              {}
            ]
          }
        ],
        "depend_pre_period": true,
        "end_time": "string",
        "expression": "0 0 0-23/1 * * ?",
        "expression_time_zone": "GMT+8",
        "period": "1 hours",
        "start_time": "2022-10-22T23:59:59+08"
      },
      "event": {
        "channel": "string",
        "concurrent": 0,
        "event_type": "KAFKA",
        "fail_policy": "SUSPEND",
        "read_policy": "LAST"
      },
      "type": "EXECUTE_ONCE"
    },
    "single_node_job_flag": true,
    "single_node_job_type": "DliSQL",
    "target_status": "SAVED"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio CreateFactoryJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.0102",
  "error_msg": "The job name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
