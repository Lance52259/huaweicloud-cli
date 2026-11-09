# CreateFlinkJarJob

This API is used to create user-defined jobs, which currently support the JAR format and run in exclusive clusters.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/streaming/flink-jobs`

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
  --checkpoint_path
    optional    string    body    Storage address of the checkpoint in the JAR file of the user. The path must be unique.
  --cu_number
    optional    integer    body    Number of CUs selected by a user for a job. The default value is 2.
  --dependency_files.[N]
    optional    array<string>    body    Name of the resource package that has been uploaded to the DLI resource management system. This parameter is used to customize dependency files. For example, **myGroup/test.cvs,myGroup/test1.csv**.
  --dependency_jars.[N]
    optional    array<string>    body    Name of the resource package that has been uploaded to the DLI resource management system. This parameter is used to customize other dependency packages. Example: **Group/test.jar,myGroup/test1.jar**.
  --desc
    optional    string    body    Job description. Length range: 0 to 512 characters.
  --entrypoint
    optional    string    body    Name of the resource package that has been uploaded to the DLI resource management system. This parameter is used to customize the JAR file where the job main class is located.
  --entrypoint_args
    optional    string    body    Job entry parameter. Multiple parameters are separated by spaces.
  --execution_agency_urn
    optional    string    body    Authorize the name of the delegation to DLI. Flink1.15 version supports configuring this parameter.
  --feature
    optional    string    body    Job feature. Type of the Flink image used by a job. **basic** indicates that the basic Flink image provided by DLI is used. **custom**: indicates that the user-defined Flink image is used.
  --flink_log_config
    optional    string    body    Flink job log level configuration (JSON format).
    Supports precise control of the global `root_logger_level` and class/package-level `loggers_level_of_class`. Options include TRACE, DEBUG, INFO, WARN, and ERROR.
    Example: {\"root_logger_level\":\"INFO\",\"loggers_level_of_class\":{\"org.apache.flink\":\"WARN\",\"org.apache.kafka.clients.consumer.KafkaConsumer\":\"DEBUG\",\"com.mycompany.job.MainFunction\":\"TRACE\"}}
  --flink_version
    optional    string    body    Flink version. This parameter is valid only when **feature** is set to **basic**. You can use this parameter with the feature parameter to specify the version of the DLI basic Flink image used for job running.
  --image
    optional    string    body    Custom image. The format is Organization name/Image name:Image version. This parameter is valid only when feature is set to custom. You can use this parameter with the feature parameter to specify a user-defined Flink image for job running. For details about how to use custom images, see the Data Lake Insight User Guide.
  --log_enabled
    optional    boolean    body    Whether to enable the job log function.
    Value **true** indicates to enable the job log function.
    **false**: indicates to disable the job log function.
    The default value is **false**.
  --main_class
    optional    string    body    Job entry class.
  --manager_cu_number
    optional    integer    body    Number of CUs on the management node selected by the user for a job, which corresponds to the number of Flink job managers. The default value is **1**.
  --obs_bucket
    optional    string    body    OBS bucket where users are authorized to save logs when **log_enabled** is set to **true**.
  --parallel_number
    optional    integer    body    Parallelism selected by a user for a job. The default value is **1**.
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
    optional    string    body    Resource configuration version. Optional values "v1", "v2". Default is "v1".
  --restart_when_exception
    optional    boolean    body    Whether to enable the function of restart upon exceptions. The default value is **false**.
  --resume_checkpoint
    optional    boolean    body    Whether the abnormal restart is recovered from the checkpoint.
  --resume_max_num
    optional    integer    body    Maximum number of retry times upon exceptions. The unit is **times/hour**. Value range: -1 or greater than 0. The default value is **-1**, indicating that the number of times is unlimited.
  --runtime_config
    optional    string    body    Custom runtime optimization parameters of a Flink job.
  --smn_topic
    optional    string    body    If a job fails, the system will send a message to users subscribed to the SMN topic.
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].value
    optional    string    body    Value
  --tm_cus
    optional    integer    body    Number of CUs for each TaskManager. The default value is **1**.
  --tm_slot_num
    optional    integer    body    Number of slots in each TaskManager. The default value is **(parallel_number*tm_cus)/(cu_number-manager_cu_number)**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CreateFlinkJarJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateFlinkJarJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "checkpoint_enabled": false,
    "checkpoint_interval": 10,
    "checkpoint_mode": 1,
    "checkpoint_path": "string",
    "cu_number": 0,
    "dependency_files": [
      {}
    ],
    "dependency_jars": [
      {}
    ],
    "desc": "Job description.",
    "entrypoint": "file",
    "entrypoint_args": "name",
    "execution_agency_urn": "string",
    "feature": "string",
    "flink_log_config": "string",
    "flink_version": "string",
    "image": "string",
    "log_enabled": true,
    "main_class": "Main.class",
    "manager_cu_number": 4,
    "name": "myjob",
    "obs_bucket": "https://cc-cm.obs.cn-north-7.ulanqab.huawei.com/2019/11/lib.zip",
    "parallel_number": 1,
    "queue_name": "queue_name",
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
    "resume_checkpoint": true,
    "resume_max_num": 0,
    "runtime_config": "string",
    "smn_topic": "Alarm information.",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tm_cus": 0,
    "tm_slot_num": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI CreateFlinkJarJob --cli-profile=profileName --cli-jsonInput=request.json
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
  "is_success": true,
  "job": {
    "job_id": 138,
    "status_desc": "Running.",
    "status_name": "running"
  },
  "message": "Flink job created."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.11016",
  "error_msg": "The OBS bucket in the job request is not authorized to DLI. Grant the OBS bucket permission to DLI."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
