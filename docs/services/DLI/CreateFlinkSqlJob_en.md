# CreateFlinkSqlJob

This API is used to submit a stream SQL job in JSON format using the POST method.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/streaming/sql-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    Job name. Length range: 0 to 57 characters.
  --checkpoint_enabled
    optional    boolean    body    Whether to enable the automatic job snapshot function.
    Value **true** indicates to enable the function.
    Value **false** indicates to disable the function.
    Default value: **false**.
  --checkpoint_interval
    optional    integer    body    Snapshot interval, in seconds. The default value is **10**.
  --checkpoint_mode
    optional    integer    body    Snapshot mode. Available values include:
    Value **1** indicates ExactlyOnce. Data is processed only once.
    Value **2** indicates AtLeastOnce. Data is processed at least once.
    The default value is **1**.
  --cu_number
    optional    integer    body    Number of CUs selected by a user for a job. The default value is **2**.
  --desc
    optional    string    body    Job description. Length range: 0 to 2,048 characters.
  --dirty_data_strategy
    optional    string    body    Dirty data policy of a job.
    **2**: save;
    **1**: Trigger a job exception;
    **0**: Ignore
    The default value is **0**.
  --edge_group_ids.[N]
    optional    array<string>    body    edge compute group id
  --execution_agency_urn
    optional    string    body    Authorize the name of the delegation to DLI. Flink1.15 version supports configuring this parameter.
  --flink_log_config
    optional    string    body    Flink job log level configuration (JSON format).
    Supports precise control of the global `root_logger_level` and class/package-level `loggers_level_of_class`. Options include TRACE, DEBUG, INFO, WARN, and ERROR.
    Example: {\"root_logger_level\":\"INFO\",\"loggers_level_of_class\":{\"org.apache.flink\":\"WARN\",\"org.apache.kafka.clients.consumer.KafkaConsumer\":\"DEBUG\",\"com.mycompany.job.MainFunction\":\"TRACE\"}}
  --flink_version
    optional    string    body    Flink version. Currently, only 1.10 and 1.12 are supported.
  --idle_state_retention
    optional    integer    body    Expiration time, in seconds. The default value is **3600**.
  --job_type
    optional    string    body    Indicates the job type. This parameter can be set to **flink_sql_job** or flink_opensource_sql_job.
    The default value is **flink_opensource_sql_job**
    If **run_mode** is set to **exclusive_cluster**, this parameter must be **flink_sql_job** or **flink_opensource_sql_job**.
    If **run_mode** is set to **shared_cluster**, this parameter must be **flink_sql_job**.
  --log_enabled
    optional    boolean    body    Whether to enable the function of uploading job logs to users' OBS buckets. The default value is **false**.
  --manager_cu_number
    optional    integer    body    Number of CUs in the JobManager selected for a job. The default value is **1**.
  --obs_bucket
    optional    string    body    OBS path where users are authorized to save the snapshot. This parameter is valid only when **checkpoint_enabled** is set to **true**. OBS path where users are authorized to save the snapshot. This parameter is valid only when **log_enabled** is set to **true**.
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
    optional    string    body    Resource configuration version. Optional values "v1", "v2". Default is "v1". Compared to the v1 template, the v2 version does not support setting the number of CUs and supports directly setting Job Manager Memory and Task Manager Memory. V1： Suitable for Flink 1.12, Flink 1.13, Flink 1.15. V2： Suitable for Flink 1.13, Flink 1.15, Flink 1.17. It is recommended to use V2 version parameter settings as a priority.
  --restart_when_exception
    optional    boolean    body    Whether to enable the function of automatically restarting a job upon job exceptions. The default value is **false**.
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
    optional    string    body    Custom runtime optimization parameters of a Flink job.
  --smn_topic
    optional    string    body    If a job fails, the system will send a message to users subscribed to the SMN topic.
  --sql_body
    optional    string    body    Stream SQL statement. Length range: 1024 x 1024 characters.
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].value
    optional    string    body    Value
  --template_id
    optional    integer    body    Template ID.If both **template_id** and **sql_body** are specified, **sql_body** prevails. If **template_id** is specified but **sql_body** is not, fill **sql_body** with the **template_id** value.
  --tm_cus
    optional    integer    body    Number of CUs for each TaskManager. The default value is **1**.
  --tm_slot_num
    optional    integer    body    Number of slots in each TaskManager. The default value is **(parallel_number*tm_cus)/(cu_number-manager_cu_number)**.
  --udf_jar_url
    optional    string    body    Name of the resource package that has been uploaded to the DLI resource management system. The UDF Jar file of the SQL job is specified by this parameter.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CreateFlinkSqlJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateFlinkSqlJob --skeleton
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
    "desc": "ECS Job.",
    "dirty_data_strategy": "\"0\"",
    "edge_group_ids": [
      {}
    ],
    "execution_agency_urn": "string",
    "flink_log_config": "string",
    "flink_version": "string",
    "idle_state_retention": 100,
    "job_type": "flink_opensource_sql_job",
    "log_enabled": false,
    "manager_cu_number": 0,
    "name": "myjob",
    "obs_bucket": "my_obs_bucket",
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
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "template_id": 100000,
    "tm_cus": 0,
    "tm_slot_num": 0,
    "udf_jar_url": "group/test.jar"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI CreateFlinkSqlJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    string    Whether the request is executed. Value true indicates that the request is executed.
  job.job_id
    integer    Job ID.
  job.status_desc
    string    Description of current job status, including the cause of abnormal status and suggestions.
  job.status_name
    string    Name of job status.
  message
    string    Messages
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "job": {
    "job_id": 148,
    "status_desc": "",
    "status_name": "job_init"
  },
  "message": "Job created."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.11032",
  "error_msg": "The SMN topic does not exist. Select an available SMN topic."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
