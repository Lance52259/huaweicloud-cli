# ListFlinkJobs

This API is used to query the list of the current user's jobs. You can set the job ID as the ID and query jobs whose IDs are greater than or less than the ID. You can also query jobs in specific status, for example, in running status or other. By default, all jobs are queried.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/streaming/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_type
    optional    string    query    Parameter explanation: job type Example: Flink_jar_job
    Constraints and limitations: not have
    Value range: Flink_sql_job (Flink SQL job) Flink_opensource_stqlejob (Flink Open Source SQL Job) Flink_sql_ edge job (Flink SQL edge job) Flink_jar_job (Flink custom job)
    Default value: not have
  --limit
    optional    integer    query    Parameter explanation: The number of data returned. Default is 10 Example: 100
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: 10
  --name
    optional    string    query    Parameter explanation: job name Example: myjob
    Constraints and limitations: A string with a length of [0,57]
    Value range: not have
    Default value: not have
  --offset
    optional    integer    query    Parameter explanation: Job offset Example: 10000
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: 0
  --order
    optional    string    query    Parameter explanation: Sort query results Example: ASC
    Constraints and limitations: not have
    Value range: asc desc
    Default value: desc
  --queue_name
    optional    string    query    Parameter explanation: queue name Example: queue1
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --root_job_id
    optional    integer    query    Parameter explanation: Edge parent job ID, used to query the child jobs of a specified edge job. Without this parameter, query all non edge jobs and edge parent jobs, excluding edge sub jobs Example: 548483
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --show_detail
    optional    boolean    query    Parameter explanation: Do you want to return the homework details information Example: false
    Constraints and limitations: not have
    Value range: true,false
    Default value: false
  --status
    optional    string    query    Parameter explanation: job status Example: job_submitting
    Constraints and limitations: not have
    Value range: job_init job_submitting job_submit_fail job_running job_running_exception job_downloading job_idle job_canceling job_cancel_success job_cancel_fail job_savepointing job_arrearage_stopped job_arrearage_recovering job_finish
    Default value: not have
  --sys_enterprise_project_name
    optional    string    query    Parameter explanation: Enterprise project name Example: DLI
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --tags
    optional    string    query    Parameter explanation: tag list Example: key_zy1=zy01,AA=aa
    Constraints and limitations: A string that conforms to the key value pair format (such as' key=value ')
    Value range: not have
    Default value: not have
  --user_name
    optional    string    query    Parameter explanation: Username, can be used as a filtering criterion Example: ei_dlics_d00352431
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListFlinkJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListFlinkJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_type": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order": "value",
    "queue_name": "value",
    "root_job_id": 1,
    "show_detail": true,
    "status": "value",
    "sys_enterprise_project_name": "value",
    "tags": "value",
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListFlinkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    string    Parameter explanation: Whether the execution of the request was successful. 'true 'indicates successful execution of the request Example: true
    Constraints and limitations: not have
    Value range: true,false
    Default value: not have
  job_list.jobs.[N].create_time
    integer    Parameter explanation: Job creation time Example: 1516952770835
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  job_list.jobs.[N].desc
    string    Parameter explanation: job description Example: 50320
    Constraints and limitations: A string with a length within the range of [0,2048]
    Value range: not have
    Default value: not have
  job_list.jobs.[N].duration
    integer    Parameter explanation: The runtime of the job, measured in milliseconds, is unique when 'show_detail' is set to 'false' Example: 30000
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  job_list.jobs.[N].edge_group_ids.[N]
    array<string>    Parameter explanation: Edge computing Group ID List Example: 62de1e1c-066e-488a8-a79d-f461a31b2ee1,2,eb00f85-99f2-4144-bcb7-d39ff47f9002
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].entrypoint_args
    string    Parameter explanation: The parameters for running jar package jobs are separated by spaces between multiple parameters. Unique when show_detail is true Example: custom.dir=/var custom.prefix=dli
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].execution_graph
    string    Parameter explanation: The homework execution plan is unique when 'show_detail' is set to 'false'
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].graph_editor_enabled
    boolean    Parameter explanation: Is the workflow diagram of the assignment editable. 'true 'indicates that the flow chart of the job can be edited,' false 'indicates that the flow chart of the job cannot be edited Example: false
    Constraints and limitations: not have
    Value range: true,false
    Default value: not have
  job_list.jobs.[N].has_savepoint
    boolean    Parameter explanation: Is there a save point for the homework. 'true' indicates that the job has a save point,'false' indicates that the job does not have a save point Example: false
    Constraints and limitations: not have
    Value range: true,false
    Default value: not have
  job_list.jobs.[N].job_config.checkpoint_enabled
    boolean    Parameter explanation: Do you want to enable the automatic snapshot function for homework Example: false
    Constraints and limitations: not have
    Value range: true,false
    Default value: false
  job_list.jobs.[N].job_config.checkpoint_interval
    integer    Parameter explanation: Snapshot interval, in seconds Example: 10
    Constraints and limitations: not have
    Value range: not have
    Default value: 10
  job_list.jobs.[N].job_config.checkpoint_mode
    string    Parameter explanation: snapshot pattern Example: exactly once
    Constraints and limitations: not have
    Value range: exactly_once at_least_once
    Default value: not have enum:
      - exactly_once
      - at_least_once
  job_list.jobs.[N].job_config.checkpoint_path
    string    Parameter explanation: Checkpoint save path Example: obs://cwk/checkpoint/
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.config_url
    string    Parameter explanation: The OBS path of the config package uploaded by the user. Example: obs://bucket-62099355b894428e8916573ae635f1f9/di-flink/lib/client.jks , obs://bucket-62099355b894428e8916573ae635f1f9/di-flink/lib/client.jks
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.cu_number
    integer    Parameter explanation: The number of CUs selected by the user for the assignment Example: 2
    Constraints and limitations: not have
    Value range: [ 2,400 ]
    Default value: 2
  job_list.jobs.[N].job_config.dependency_files.[N]
    array<string>    Parameter explanation: The user has uploaded the resource package name to the DLI resource management system, and the dependency file for the user-defined job Example: ["zsdas/wordcount.jar", "ygj/flink-dis-to-kafka-v5.jar"]
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.dependency_jars.[N]
    array<string>    Parameter explanation: The user has uploaded the resource package name to the DLI resource management system, and other dependency packages for the user-defined job Example: ["zsdas/wordcount. jar", "ygj/flink-dis-to-kafka-v5.jar"]
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.dirty_data_strategy
    string    Parameter explanation: Homework dirty data strategy Example: 0
    Constraints and limitations: not have
    Value range: 0 (ignored) 1 (throws exception) 2: ObsDir (Save, obsDir represents dirty data storage path)
    Default value: not have
  job_list.jobs.[N].job_config.edge_group_ids.[N]
    array<string>    Parameter explanation: Edge computing Group ID List Example: 62de1e1c-066e-488a8-a79d-f461a31b2ee1,2,eb00f85-99f2-4144-bcb7-d39ff47f9002
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.entrypoint
    string    Parameter explanation: The user has uploaded the resource package name to the DLI resource management system, and the user has customized the jar package containing the main class of the job Example: obs://test/demo/WindowJoin.jar
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.execution_agency_urn
    string    Parameter explanation: The agency name authorized to DLI. This parameter is supported for configuration in the Flink 1.15 version. Example: agency
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.executor_cu_number
    integer    Parameter explanation: Calculate the number of CU nodes Example: 0
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  job_list.jobs.[N].job_config.executor_number
    integer    Parameter explanation: Number of calculation nodes used for homework Example: 0
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  job_list.jobs.[N].job_config.feature
    string    Parameter explanation: Customize homework characteristics. Indicates the Flink image type used by the user for the job. Basic:
      Refers to using the basic Flink image provided by DLI. Custom: Refers to using a user-defined Flink image
    Example: Basic
    Constraints and limitations: not have
    Value range: Basic: Refers to using the basic Flink image provided by DLI Custom: Refers to using a user-defined Flink image
    Default value: not have
  job_list.jobs.[N].job_config.flink_log_config
    string    Flink job log level configuration (JSON format).
    Supports precise control of the global `root_logger_level` and class/package-level `loggers_level_of_class`. Options include TRACE, DEBUG, INFO, WARN, and ERROR.
    Example: {\"root_logger_level\":\"INFO\",\"loggers_level_of_class\":{\"org.apache.flink\":\"WARN\",\"org.apache.kafka.clients.consumer.KafkaConsumer\":\"DEBUG\",\"com.mycompany.job.MainFunction\":\"TRACE\"}}
  job_list.jobs.[N].job_config.flink_version
    string    Parameter explanation: Flink version. When the user sets "feature" to "basic", this parameter takes effect. Users can specify the version of DLI basic Flink image used for job execution by using it in conjunction with the "feature" parameter Example: 1.17
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.graph_editor_data
    string    Parameter explanation: Flow chart editing data
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.graph_editor_enabled
    boolean    Parameter explanation: Flow chart editing switch Example: false
    Constraints and limitations: not have
    Value range: not have
    Default value: false
  job_list.jobs.[N].job_config.idle_state_retention
    integer    Parameter explanation: Idle state expiration period Example: 3600
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  job_list.jobs.[N].job_config.image
    string    Parameter explanation: Customize the image. The format is: organization name/image name: image version. When the user sets "feature" to "custom", this parameter takes effect. Users can specify the use of custom Flink images for job execution by using them in conjunction with the "feature" parameter Example: DLI/Spark:2.4.8
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.log_enabled
    boolean    Parameter explanation: Do you want to enable log storage Example: false
    Constraints and limitations: not have
    Value range: true,false
    Default value: false
  job_list.jobs.[N].job_config.manager_cu_number
    integer    Parameter explanation: Number of CU management units Example: 1
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  job_list.jobs.[N].job_config.obs_bucket
    string    Parameter explanation: OBS bucket name Example: obs demo
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.operator_config
    string    Parameter explanation: Parallelism parameters for each operator, displaying the operator IDs and parallelism in JSON format Example: 'Operator_st': [ { 'id': '0a448493b4782967b150582570326227', 'parallelism': 1 }, { 'id': '6d2677a0ecc3fd0b72ec675ef8f4', 'parallelism': 1 }, { 'id': 'ea632d67b7d595e5b851708ae9ad79d6', 'parallelism': 1 }, { 'id': 'ddb598ad156ed281023ba4eebbe487e3', 'parallelism': 1 }, { ID ":" bc764CD8DDF7A0CFF126F51C16239658 "," parallelism ": 1 } ] }"
    Constraints and limitations: String in JSON format
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.parallel_number
    integer    Parameter explanation: The number of parallel jobs set by the user is unique when 'show_detail' is set to 'true' Example: 1
    Constraints and limitations: not have
    Value range: [ 1,2000 ]
    Default value: 1
  job_list.jobs.[N].job_config.real_cu_number
    integer    Parameter explanation: Actual number of CUs used Example: 0
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: 0
  job_list.jobs.[N].job_config.resource_config.jobmanager_resource_spec.cpu
    number    The number of CPU cores that can be used.
  job_list.jobs.[N].job_config.resource_config.jobmanager_resource_spec.memory
    string    Available memory.
  job_list.jobs.[N].job_config.resource_config.max_slot
    integer    This parameter is used to set the number of parallel tasks that a single TaskManager can provide. Each Task Slot can execute one task in parallel. Adding Task Slot can improve the parallel processing capability of Task Manager, but it will also increase resource consumption. The number of Task Slot is associated with the number of CPUs in Task Manager, as each CPU can provide one Task Slot. The default value for a single TM Slot is 1. The minimum number of parallelism cannot be less than 1.
  job_list.jobs.[N].job_config.resource_config.parallel_number
    integer    The parallel number of a job refers to the number of subtasks executed in parallel by each operator in the job, and the number of subtasks of an operator is the parallelism of its corresponding operator. The default value is "1".
  job_list.jobs.[N].job_config.resource_config.taskmanager_resource_spec.cpu
    number    The number of CPU cores that can be used.
  job_list.jobs.[N].job_config.resource_config.taskmanager_resource_spec.memory
    string    Available memory.
  job_list.jobs.[N].job_config.resource_config_version
    string    Resource configuration version. Optional values "v1", "v2". Default is "v1".
  job_list.jobs.[N].job_config.restart_when_exception
    boolean    Parameter explanation: Is the abnormal restart function enabled Example: false
    Constraints and limitations: not have
    Value range: true,false
    Default value: not have
  job_list.jobs.[N].job_config.resume_checkpoint
    boolean    Parameter explanation: When an abnormal automatic restart occurs, should it be restored from the latest checkpoint? Default is false Example: 0
    Constraints and limitations: not have
    Value range: true,false
    Default value: false
  job_list.jobs.[N].job_config.resume_max_num
    integer    Parameter explanation: The maximum number of abnormal retries. -1 represents infinity Example: -1
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.root_id
    integer    Parameter explanation: Parent homework ID Example: 11
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.runtime_config
    string    Parameter explanation: Custom optimization parameters for Flink job runtime Example: "[ { \ "key \": \ "high availability \", \ "value \": \ "org. Apache. link. Kubernetes. high availability. Kubernetes HaServicesFactory \" }, { \ "key \": \ "Kubernetes. jobmanager. duplicates \", \ "value \": \ "2 \" }, { \ "key \": \ "high availability. storageDirt \", \ "value \":\“ obs://fz-test/test \" } ]"
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.smn_topic
    string    Parameter explanation: When the homework is abnormal, push alarm information to the SMN topic Example: cs_job-exception
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.static_estimator_config
    string    Parameter explanation: Static flow graph resource estimation parameters, presented in JSON format Example: 'Operator_st': [ { 'id': '0a448493b4782967b150582570326227', 'parallelism': 1 }, { 'id': '6d2677a0ecc3fd0b72ec675ef8f4', 'parallelism': 1 }, { 'id': 'ea632d67b7d595e5b851708ae9ad79d6', 'parallelism': 1 }, { 'id': 'ddb598ad156ed281023ba4eebbe487e3', 'parallelism': 1 }, { ID ":" bc764CD8DDF7A0CFF126F51C16239658 "," parallelism ": 1 } ] }"
    Constraints and limitations: String in JSON format
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_config.tm_cus
    integer    Parameter explanation: Number of CUs occupied by a single TM Example: 1
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  job_list.jobs.[N].job_config.tm_slot_num
    integer    Parameter explanation: Number of single TM slots Example: 1
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  job_list.jobs.[N].job_config.udf_jar_url
    string    Parameter explanation: The user has uploaded the resource package name to the DLI resource management system, and the udf jar of the user's SQL job is passed in through this parameter Example: obs://cs-append/jar/udf/flink-1.13-demo-1.0-udf.jar   obs://onlyci-7/flink/udx.jar
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_id
    integer    Parameter explanation: Assignment ID Example: 50320
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].job_type
    string    Parameter explanation: job type Example: Flink_jar_job
    Constraints and limitations: not have
    Value range: Flink_sql_job Flink_opensource_sql_job Flink_sql_edge job Flink_jar_job
    Default value: not have
  job_list.jobs.[N].main_class
    string    Parameter explanation: The main class of the jar package is unique when 'show_detail' is set to 'false' Example: org.apache.spark.examples.streaming.JavaQueueStream
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].name
    string    Parameter explanation: job name Example: test
    Constraints and limitations: A string with a length in the range of [0,57]
    Value range: not have
    Default value: not have
  job_list.jobs.[N].project_id
    string    Parameter explanation: The user ID to which the assignment belongs is unique when 'show_detail' is set to 'true' Example: 48cc2c48765f481480c7db940d6409d1
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].queue_name
    string    Parameter explanation: queue name Example: Flink_17_queue
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].restart_times
    integer    Parameter explanation: Number of restarts Example: 0
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  job_list.jobs.[N].root_id
    integer    Parameter explanation: Unique when 'show_detail' is set to 'false' for the parent assignment ID Example: -1
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].run_mode
    string    Parameter explanation: Job running mode, unique when show_detail is true Example: shared_cluster
    Constraints and limitations: not have
    Value range: shared_cluster exclusive_cluster edge_node
    Default value: not have
  job_list.jobs.[N].savepoint_path
    string    Parameter explanation: Save point path Example: obs://cwk/savepoint/
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].sql_body
    string    Parameter explanation: Stream SQL statement, unique when 'show_detail' is set to 'false' Example: select * from source_table
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].start_time
    integer    Parameter explanation: Starting time of homework Example: 1516952710740
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  job_list.jobs.[N].status
    string    Parameter explanation: job status Example: job_running
    Constraints and limitations: not have
    Value range: job_init job_submitting job_submit_fail job_running job_running_exception job_downloading job_idle job_canceling job_cancel_success job_cancel_fail job_savepointing job_arrearage_stopped job_arrearage_recovering job_finish
    Default value: not have
  job_list.jobs.[N].status_desc
    string    Parameter explanation: User Name Example: Description of homework status
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].update_time
    integer    Parameter explanation: The homework update time is unique when 'show_detail' is set to 'false' Example: 1516952770835
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  job_list.jobs.[N].user_id
    string    Parameter explanation: The user ID to which the assignment belongs is unique when 'show_detail' is set to 'true' Example: ac4eaa30363940c8ab099d55eb1538e
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_list.jobs.[N].user_name
    string    Parameter explanation: User Name Example: testuser
    Constraints and limitations: A string with a length within the range of [1,128]
    Value range: not have
    Default value: not have
  job_list.total_count
    integer    Parameter explanation: Number of homework query results Example: 1
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  message
    string    Parameter explanation: System prompt message, when executed successfully, the message may be empty Example: success
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "job_list": {
    "jobs": [
      {
        "create_time": 1578892414688,
        "desc": "",
        "duration": 0,
        "graph_editor_enabled": false,
        "has_savepoint": false,
        "job_id": 146,
        "job_type": "flink_sql_job",
        "name": "aaaaa",
        "root_id": -1,
        "status": "job_init",
        "status_desc": "",
        "user_name": ""
      }
    ],
    "total_count": 26
  },
  "message": "Job list queried."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.23001",
  "error_msg": "Job list query failed. The offset parameter is incorrect. Set the offset parameter to a value greater than or equal to 0."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
