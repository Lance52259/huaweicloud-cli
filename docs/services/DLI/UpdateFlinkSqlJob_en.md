# UpdateFlinkSqlJob

This API is used to update a SQL job.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/streaming/sql-jobs/{{job_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    integer    path    Job ID.
  --checkpoint_enabled
    optional    boolean    body    Whether to enable the automatic job snapshot function.
    **true**: indicates to enable the function.
    **false**: indicates to disable the function.
    Default value: **false**.
  --checkpoint_interval
    optional    integer    body    Snapshot interval, expressed by seconds. The default value is 10.
  --checkpoint_mode
    optional    integer    body    Snapshot mode. The values include:
    Value **1** indicates ExactlyOnce. Data is processed only once.
    Value **2** indicates AtLeastOnce. Data is processed at least once.
    The default value is **1**.
  --cu_number
    optional    integer    body    Number of CUs selected for a job. The default value is **2**.
  --desc
    optional    string    body    Job description. Length range: 0 to 2,048 characters.
  --dirty_data_strategy
    optional    string    body    Dirty data policy of a job.
    **2**: save;
    **1**: Trigger a job exception;
    **0**: Ignore
    The default value is **0**.
  --edge_group_ids.[N]
    optional    array<string>    body    List of edge computing group IDs.
  --execution_agency_urn
    optional    string    body    Authorize the name of the delegation to DLI. Flink1.15 version supports configuring this parameter.
  --flink_log_config
    optional    string    body    Flink job log level configuration (JSON format).
    Supports precise control of the global `root_logger_level` and class/package-level `loggers_level_of_class`. Options include TRACE, DEBUG, INFO, WARN, and ERROR.
    Example: {\"root_logger_level\":\"INFO\",\"loggers_level_of_class\":{\"org.apache.flink\":\"WARN\",\"org.apache.kafka.clients.consumer.KafkaConsumer\":\"DEBUG\",\"com.mycompany.job.MainFunction\":\"TRACE\"}}
  --flink_version
    optional    string    body    Flink version. Currently, only 1.10 and 1.12 are supported.
  --idle_state_retention
    optional    integer    body    Expiration time, in seconds. The default value is 3600.
  --log_enabled
    optional    boolean    body    Whether to enable the function of uploading job logs to users' OBS buckets. The default value is false.
  --manager_cu_number
    optional    integer    body    Number of CUs in the JobManager selected for a job. The default value is 1.
  --name
    optional    string    body    Job name. Length range: 0 to 57 characters.
  --obs_bucket
    optional    string    body    OBS path where users are authorized to save the snapshot. This parameter is valid only when **checkpoint_enabled** is set to **true**. OBS path where users are authorized to save the snapshot. This parameter is valid only when **log_enabled** is set to **true**.
  --operator_config
    optional    string    body    Degree of parallelism (DOP) of an operator.
  --parallel_number
    optional    integer    body    Number of parallel jobs set by a user. The default value is **1**.
  --queue_name
    optional    string    body    Queue name. Length range: 1 to 128 characters.
  --resource_config.jobmanager_resource_spec.cpu
    optional    number    body    The number of CPU cores that can be used.
  --resource_config.jobmanager_resource_spec.memory
    optional    string    body    Available memory.
  --resource_config.max_slot
    optional    integer    body    This parameter is used to set the number of parallel tasks that a single TaskManager can provide. Each Task Slot can execute one task in parallel. Adding Task Slot can improve the parallel processing capability of Task Manager, but it will also increase resource consumption. The number of Task Slot is associated with the number of CPUs in Task Manager, as each CPU can provide one Task Slot. The default value for a single TM Slot is 1. The minimum number of parallelism cannot be less than 1.
  --resource_config.parallel_number
    optional    integer    body    The parallel number of a job refers to the number of subtasks executed in parallel by each operator in the job, and the number of subtasks of an operator is the parallelism of its corresponding operator. The default value is "1".
  --resource_config.taskmanager_resource_spec.cpu
    optional    number    body    The number of CPU cores that can be used.
  --resource_config.taskmanager_resource_spec.memory
    optional    string    body    Available memory.
  --resource_config_version
    optional    string    body    Resource configuration version. Optional values "v1", "v2". Default is "v1". Compared to the v1 template, the v2 version does not support setting the number of CUs and supports directly setting Job Manager Memory and Task Manager Memory. V1：Suitable for Flink 1.12, Flink 1.13, Flink 1.15. V2：Suitable for Flink 1.13, Flink 1.15, Flink 1.17. It is recommended to use V2 version parameter settings as a priority.
  --restart_when_exception
    optional    boolean    body    Whether to enable automatic restart upon job exceptions. The default value is false.
  --resume_checkpoint
    optional    boolean    body    Whether the abnormal restart is recovered from the checkpoint.
  --resume_max_num
    optional    integer    body    Maximum number of retry times upon exceptions. The unit is **times/hour**. Value range: -1 or greater than 0. The default value is **-1**, indicating that the number of times is unlimited.
  --run_mode
    optional    string    body    Job running mode. The options are as follows:
    **shared_cluster**: indicates that the job is running on a shared cluster.
    **exclusive_cluster**: indicates that the job is running on an exclusive cluster.
    **edge_node** indicates that the job is running on an edge node.
    The default value is **shared_cluster**.
  --runtime_config
    optional    string    body    Customizes optimization parameters when a Flink job is running.
  --smn_topic
    optional    string    body    If a job fails, the system will send a message to users subscribed to the SMN topic.
  --sql_body
    optional    string    body    Stream SQL statement. Length range: 0 to 1024 x 1024 characters.
  --static_estimator_config
    optional    string    body    Traffic or hit ratio of each operator, which is a character string in JSON format. Example:
    {"operator_list":[
      {"id":"0a448493b4782967b150582570326227","rate_factor":0.55},
      {"id":"6d2677a0ecc3fd8df0b72ec675edf8f4","rate_factor":1},
      {"id":"ea632d67b7d595e5b851708ae9ad79d6","rate_factor":0.55},
      {"id":"bc764cd8ddf7a0cff126f51c16239658","output_rate":2000}
    ]}
  --tm_cus
    optional    integer    body    Number of CUs for each TaskManager. The default value is 1.
  --tm_slot_num
    optional    integer    body    Number of slots in each TaskManager. The default value is **(parallel_number*tm_cus)/(cu_number-manager_cu_number)**.
  --udf_jar_url
    optional    string    body    Name of the resource package that has been uploaded to the DLI resource management system. The UDF Jar file of the SQL job is specified by this parameter.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI UpdateFlinkSqlJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UpdateFlinkSqlJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "checkpoint_enabled": false,
    "checkpoint_interval": 10,
    "checkpoint_mode": 1,
    "cu_number": 2,
    "desc": "ECS Job",
    "dirty_data_strategy": "\"0\"",
    "edge_group_ids": [
      {}
    ],
    "execution_agency_urn": "string",
    "flink_log_config": "string",
    "flink_version": "string",
    "idle_state_retention": 3600,
    "log_enabled": false,
    "manager_cu_number": 0,
    "name": "myjob",
    "obs_bucket": "my_obs_bucket",
    "operator_config": "string",
    "parallel_number": 1,
    "queue_name": "queue",
    "resource_config": {
      "jobmanager_resource_spec": {
        "cpu": 0,
        "memory": "string"
      },
      "max_slot": 0,
      "parallel_number": 0,
      "taskmanager_resource_spec": {
        "cpu": 0,
        "memory": "string"
      }
    },
    "resource_config_version": "string",
    "restart_when_exception": false,
    "resume_checkpoint": false,
    "resume_max_num": 0,
    "run_mode": "shared_cluster",
    "runtime_config": "string",
    "smn_topic": "cs_job_exception",
    "sql_body": "select * from source_table",
    "static_estimator_config": "string",
    "tm_cus": 0,
    "tm_slot_num": 0,
    "udf_jar_url": "group/test.jar"
  },
  "path": {
    "job_id": 1,
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI UpdateFlinkSqlJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    string    Whether the request is executed. Value true indicates that the request is executed.
  job.update_time
    integer    Job update time, in milliseconds.
  message
    string    Message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "job": {
    "update_time": 1578905682534
  },
  "message": "Job updated."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.12004",
  "error_msg": "The job does not exist. Check the reason or create a job."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
