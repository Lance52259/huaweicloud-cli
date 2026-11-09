# ListTrainingJobs

This API is used to query the the created training jobs that meet the search criteria.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/training-job-searches`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --filters.[N].key
    optional    string    body    Key of the grouping condition.
  --filters.[N].operator
    optional    string    body    Grouping condition key operators. The options are **between**, **like**, **in**, and **not** .
  --filters.[N].value.[N]
    optional    array<string>    body    Value of the grouping condition key.
  --group_by
    optional    string    body    Condition for grouping the jobs to be queried.
  --host_ips.[N]
    optional    array<string>    body    **Parameter Description**: Filters the training job list by the host IP addresses of the nodes where training instances are running.
    **Constraints**:
      - A maximum of 10 IP addresses are supported.
      - Each element must be a valid IPv4 or IPv6 address.
      - When this parameter is specified, the `create_time` condition in `filters` must also be satisfied. If `create_time` is not specified, the default time range is the most recent 31 days, and the time span cannot exceed 31 days.
    **Matching Rules**:
      - Multiple IP addresses are matched using **OR**. A job is matched if any specified IP address is matched.
    **Value Range**: None.
    **Default Value**: If this parameter is not specified, jobs are not filtered by IP address.
  --limit
    optional    integer    body    Number of records on each page for querying jobs. The value ranges from **1** to **50**.
  --offset
    optional    integer    body    Number of pages for querying jobs. The minimum value is **0**. For example, if this parameter is set to **0**, the query starts from the first page.
  --order
    optional    string    body    Order of queried jobs. The default value is **desc**, indicating the descending order. You can also set this parameter to **asc**, indicating the ascending order.
  --sort_by
    optional    string    body    Metric for sorting jobs to be queried. **create_time** is used by default for sorting.
  --tags.[N].key
    optional    string    body    **Parameter Description**: Tag key.
    **Constraints**:
      - This parameter is mandatory.
      - The length must be from 1 to 128 characters.
      - The first and last characters cannot be spaces.
      - Only letters, digits, spaces, and the following characters are supported: `_ . : = + - @`.
    **Value Range**: A string that complies with the tag key naming rules.
    **Default Value**: None.
  --tags.[N].values.[N]
    optional    array<string>    body    **Parameter Description**: List of tag values used together with `key` to filter jobs.
    **Constraints**:
      - This parameter is optional.
      - A maximum of 10 values are supported.
      - The length of each value must be from 0 to 255 characters.
      - Only letters, digits, spaces, and the following characters are supported: `_ . : / = + - @`.
    **Value Range**:
      - If specific values are provided, jobs matching `key=value` are returned.
      - If this parameter is not specified, an empty array is specified, or an empty string is specified, jobs containing the specified `key` are returned regardless of the value.
    **Default Value**: None.
  --train_type
    optional    string    body    **Definition**: When the joint query of custom jobs and fine-tuning jobs is enabled, only custom jobs or fine-tuning jobs are displayed.
    **Constraints**: N/A.
    **Range**:
      - **job**: Only custom jobs are queried.
      - **ftjob**: Only fine-tuning jobs are queried.
    **Default Value**: N/A.
  --workspace_id
    optional    string    body    **Definition**: Workspace ID.
    **Constraints**: N/A.
    **Range**: 0 or a string of 32 characters.
    **Default Value**: **0**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListTrainingJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListTrainingJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "filters": [
      {
        "key": "string",
        "operator": "string",
        "value": [
          {}
        ]
      }
    ],
    "group_by": "string",
    "host_ips": [
      {}
    ],
    "limit": 0,
    "offset": 0,
    "order": "string",
    "sort_by": "string",
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "train_type": "string",
    "workspace_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListTrainingJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of queried jobs of the current user.
  count
    integer    Total number of jobs that meet the search criteria of the current user.
  limit
    integer    Number of records on each page for querying jobs. The value ranges from **1** to **50**.
  offset
    integer    Number of pages for querying jobs. The minimum value is **0**. For example, if this parameter is set to **0**, the query starts from the first page.
  sort_by
    string    Metric for sorting jobs to be queried. **create_time** is used by default for sorting.
  order
    string    Order of queried jobs. The default value is **desc**, indicating the descending order. You can also set this parameter to **asc**, indicating the ascending order.
  group_by
    string    Condition for grouping the jobs to be queried.
  workspace_id
    string    Workspace where a job is located. The default value is **0**.
  ai_project
    string    AI project to which a job belongs. The default value is **default-ai-project**.
  train_type
    string    **Definition**: When the joint query of custom jobs and fine-tuning jobs is enabled, only custom jobs or fine-tuning jobs are displayed.
    **Range**:
        - **job**: Only custom jobs are queried.
        - **ftjob**: Only fine-tuning jobs are queried.
  items.[N].kind
    string    **Definition**: Type of a training job.
    **Range**
    - **job**: common job
    - **federated_pool_job**: resource pool federated job
    - **edge_job**: edge job
    - **hetero_job**: heterogeneous job
    - **mrs_job**: MRS job
    - **autosearch_job**: auto search job
    - **diag_job**: diagnosis job
    - **visualization_job**: visualization job
  items.[N].metadata.id
    string    **Definition**: Training job ID, which is generated and returned by ModelArts after a training job is created.
    **Range**: N/A
  items.[N].metadata.name
    string    **Definition**: Name of a training job.
    **Range**: The value must contain 1 to 64 characters consisting of only digits, letters, underscores (_), and hyphens (-).
  items.[N].metadata.workspace_id
    string    **Definition**: Workspace where a specified job is located.
    **Range**: N/A
  items.[N].metadata.description
    string    **Definition**: Definition of a training job.
    **Range**: N/A
  items.[N].metadata.create_time
    integer    **Definition**: Time when a training job was created, in milliseconds. The value is generated and returned by ModelArts after a training job is created.
    **Range**: N/A
  items.[N].metadata.user_name
    string    **Definition**: Username for creating a training job. The username is generated and returned by ModelArts after a training job is created.
    **Range**: N/A
  items.[N].metadata.annotations.{*}
    string    **Definition**: Advanced functions of a training job.
  items.[N].metadata.training_experiment_reference.name
    string    **Parameter Explanation**: Experiment name. 
    **Constraints and Limitations**: Maximum length of 64 characters. Special characters are not supported.
    **Value Range**: N/A.
    **Default Value**: N/A.
  items.[N].metadata.training_experiment_reference.id
    string    **Parameter Explanation**: Experiment ID.
    **Value Range**: N/A.
  items.[N].metadata.training_experiment_reference.serial_number
    string    **Parameter Explanation**: The sequence number of the current training job within its associated training experiment.
    **Constraints and Limitations**: N/A.
    **Value Range**: N/A.
    **Default Value**: Defaults to 0.
  items.[N].status.phase
    string    Level-1 status of a training job. The options are:
    - Creating: The gateway is being created.
    - Pending: waiting
    - Running
    - Failed: The task fails to be executed.
    - Completed: completed
    - Terminating: The task is being stopped.
    - Terminated: stopped
    - Abnormal: abnormal
  items.[N].status.secondary_phase
    string    The level-2 status of a training job is an internal detailed status, which may be added, modified, or deleted. Dependency is not recommended. The options are:
    - Creating: The gateway is being created.
    - Queuing: queuing
    - Running
    - Failed: The task fails to be executed.
    - Completed: completed
    - Terminating: The task is being stopped.
    - Terminated: stopped
    - CreateFailed: The creation fails.
    - TerminatedFailed: The service fails to be stopped.
    - Unknown: unknown status
    - Lost: abnormal
  items.[N].status.duration
    integer    Running duration of a training job, in milliseconds
  items.[N].status.node_count_metrics.[N].[N]
    array<integer>    -
  items.[N].status.tasks.[N]
    array<string>    Tasks of a training job.
  items.[N].status.start_time
    integer    Start time of a training job. The value is in timestamp format.
  items.[N].status.task_statuses.[N].task
    string    Task of a training job.
  items.[N].status.task_statuses.[N].exit_code
    integer    Exit code of a training job task.
  items.[N].status.task_statuses.[N].message
    string    Error message of a training job task.
  items.[N].status.running_records.[N].start_at
    integer    Unix timestamp of the start time in the current running record, in seconds.
  items.[N].status.running_records.[N].end_at
    integer    Unix timestamp of the end time in the current running record, in seconds.
  items.[N].status.running_records.[N].xpu_start_at
    integer    **Definition**: Unix timestamp of the accelerator card startup time in the current running record, in seconds.
    **Range**: N/A
  items.[N].status.running_records.[N].start_type
    string    Startup mode of the current running record.
    - **init_or_rescheduled**: This startup is the first running after scheduling, including the first startup and the running after scheduling recovery.
    - **restarted**: This startup is not the first running after scheduling but the running after a process restart.
  items.[N].status.running_records.[N].end_reason
    string    Reason why the current running record ends.
  items.[N].status.running_records.[N].end_related_task
    string    ID of the task worker that causes the end of the current running record, for example, **worker-0**.
  items.[N].status.running_records.[N].end_recover
    string    Fault tolerance policy used after the current running record ends. The enums are as follows:
    - **npu_proc_restart**: NPU in-place hot recovery
    - **gpu_proc_restart**: GPU in-place hot recovery
    - **proc_restart**: Process in-place recovery
    - **pod_reschedule**: Pod-level rescheduling
    - **job_reschedule**: Job-level rescheduling
    - **job_reschedule_with_taint**: Isolated job-level rescheduling
  items.[N].status.running_records.[N].end_recover_before_downgrade
    string    Tolerance policy used after the current running record ends and before the fault tolerance policy is degraded. The options are the same as those of **end_recover**.
  items.[N].status.running_records.[N].recover_records.[N].recover_start_at
    integer    Unix timestamp of the start time of the fault tolerance policy, in seconds. The timestamp is also the fault occurrence time.
  items.[N].status.running_records.[N].recover_records.[N].recover_end_at
    integer    Unix timestamp of the end time of the fault tolerance policy, in seconds.
  items.[N].status.running_records.[N].recover_records.[N].recover
    string    Fault tolerance policy. Options:
    
    - **npu_step_retry**: step recomputation
    - **npu_proc_restart**: NPU in-place hot recovery
    - **proc_restart**: in-place process recovery
    - **pod_reschedule**: pod-level rescheduling
    - **job_reschedule**: job-level rescheduling
    - **job_reschedule_with_taint**: isolated job-level rescheduling
  items.[N].status.running_records.[N].recover_records.[N].fault_scenario
    string    Fault scenario. Options:
    
    - **chip_fault**: chip fault
    - **node_fault**: node fault
    - **job_failed**: job exit upon a failure
    - **job_hanged**: job suspension
    - **job_subhealth**: job subhealth
    - **error_in_log**: log exception
  items.[N].status.running_records.[N].recover_records.[N].reason
    string    Cause of the fault.
  items.[N].status.running_records.[N].recover_records.[N].related_task
    string    ID of the task worker that causes the end of the current running record, for example, **worker-0**.
  items.[N].status.running_records.[N].recover_records.[N].recover_result
    string    Execution result of the fault. Options:
    
    - **recovering**: executing
    - **success**: successful
    - **failed**: failed
    - **downgrade**: policy downgrade
  items.[N].status.retention_time
    integer    **Parameter Description**: The duration for which the job has been retained.
    **Constraints**: This parameter is returned only when `reserved_time` is set during training job creation.
    **Value Range**: None.
    **Default Value**: None.
  items.[N].status.task_ips.[N].task
    string    Task name, for example, worker-0.
  items.[N].status.task_ips.[N].ip
    string    Task IP address.
  items.[N].status.task_ips.[N].host_ip
    string    Host IP address.
    **Constraints**: This parameter is returned only for jobs running in dedicated resource pools. For jobs running in public resource pools, this parameter is empty.
  items.[N].status.task_ips.[N].schedule_count
    integer    Number of times the current task has been scheduled. The default value is 1.
    The value increases in scenarios such as rescheduling and preemption.
  items.[N].algorithm.id
    string    Algorithm used by a training job. The options are as follows:
      - **id**: Only the algorithm ID is used.
      - **subscription_id+item_version_id**: The subscription ID and version ID of the algorithm are used.
      - **code_dir+boot_file**: The code directory and boot file of the training job are used.
  items.[N].algorithm.name
    string    Algorithm name.
  items.[N].algorithm.subscription_id
    string    Subscription ID of a subscribed algorithm, which must be used with **item_version_id**
  items.[N].algorithm.item_version_id
    string    Version ID of the subscribed algorithm, which must be used with **subscription_id**
  items.[N].algorithm.code_dir
    string    Code directory of a training job, for example, /usr/app/. This parameter must be set together with boot_file. If id or subscription_id+item_version_id has been set for boot_file, you do not need to set this parameter.
  items.[N].algorithm.boot_file
    string    Boot file of a training job, which needs to be stored in the code directory. for example, **/usr/app/boot.py**. This parameter must be used together with code_dir. If id or subscription_id+item_version_id has been set for code_dir, you do not need to set this parameter.
  items.[N].algorithm.autosearch_config_path
    string    YAML configuration path of an auto search job. An OBS URL is required. For example, obs://bucket/file.yaml.
  items.[N].algorithm.autosearch_framework_path
    string    Framework code directory of auto search jobs. An OBS URL is required. For example, obs://bucket/files/.
  items.[N].algorithm.command
    string    Boot command for starting the container of a custom image for a training job. For example, **python train.py**.
  items.[N].algorithm.parameters.[N].name
    string    Parameter name.
  items.[N].algorithm.parameters.[N].value
    string    Parameter value.
  items.[N].algorithm.parameters.[N].description
    string    Parameter description.
  items.[N].algorithm.parameters.[N].constraint.type
    string    Parameter type.
  items.[N].algorithm.parameters.[N].constraint.editable
    boolean    Whether the parameter is editable.
  items.[N].algorithm.parameters.[N].constraint.required
    boolean    Whether the parameter is mandatory.
  items.[N].algorithm.parameters.[N].constraint.sensitive
    boolean    Whether the parameter is sensitive This function is not implemented currently.
  items.[N].algorithm.parameters.[N].constraint.valid_type
    string    Valid type.
  items.[N].algorithm.parameters.[N].constraint.valid_range.[N]
    array<string>    Valid range.
  items.[N].algorithm.parameters.[N].i18n_description.language
    string    International language[. The options are as follows:
    - zh-cn (Chinese)
    - En-us] (tag:hc,hk)
  items.[N].algorithm.parameters.[N].i18n_description.description
    string    Description of an international language.
  items.[N].algorithm.policies.auto_search.skip_search_params
    string    Hyperparameter parameters that need to be skipped.
  items.[N].algorithm.policies.auto_search.reward_attrs.[N].name
    string    Metric name.
  items.[N].algorithm.policies.auto_search.reward_attrs.[N].mode
    string    Search mode.
    - **max**: A larger metric value is preferred.
    - **min**: A smaller metric value is preferred.
  items.[N].algorithm.policies.auto_search.reward_attrs.[N].regex
    string    Regular expression of a metric.
  items.[N].algorithm.policies.auto_search.search_params.[N].name
    string    Hyperparameter name.
  items.[N].algorithm.policies.auto_search.search_params.[N].param_type
    string    Parameter type.
    - **continuous**: The hyperparameter is of the continuous type. When an algorithm is used in a training job, continuous hyperparameters are displayed as text boxes on the console.
    - **discrete**: The hyperparameter is of the discrete type. When an algorithm is used in a training job, discrete hyperparameters are displayed as drop-down lists on the console.
  items.[N].algorithm.policies.auto_search.search_params.[N].lower_bound
    string    Lower bound of the hyperparameter.
  items.[N].algorithm.policies.auto_search.search_params.[N].upper_bound
    string    Upper bound of the hyperparameter.
  items.[N].algorithm.policies.auto_search.search_params.[N].discrete_points_num
    string    Number of discrete points of a continuous hyperparameter.
  items.[N].algorithm.policies.auto_search.search_params.[N].discrete_values.[N]
    array<string>    List of discrete hyperparameter values.
  items.[N].algorithm.policies.auto_search.algo_configs.[N].name
    string    Name of the search algorithm.
  items.[N].algorithm.policies.auto_search.algo_configs.[N].params.[N].key
    string    Parameter key.
  items.[N].algorithm.policies.auto_search.algo_configs.[N].params.[N].value
    string    Parameter value.
  items.[N].algorithm.policies.auto_search.algo_configs.[N].params.[N].type
    string    Parameter type.
  items.[N].algorithm.inputs.[N].name
    string    **Definition**: Name of the data input channel.
    **Range**: N/A
  items.[N].algorithm.inputs.[N].description
    string    **Definition**: Description of the data input channel.
    **Range**: N/A
  items.[N].algorithm.inputs.[N].local_dir
    string    **Definition**: Local path of the container to which the data input channels are mapped. Example: **/home/ma-user/modelarts/inputs/data_url_0**
    **Range**: N/A
  items.[N].algorithm.inputs.[N].access_method
    string    **Definition**: Access method of the input data channel path (**local_dir**).
    **Range**:
    - **parameter**: hyperparameters
    - **env**: environment variables
  items.[N].algorithm.inputs.[N].remote.dataset.id
    string    **Definition**: Dataset ID of a training job.
    **Range**: N/A
  items.[N].algorithm.inputs.[N].remote.dataset.version_id
    string    **Definition**: Dataset version ID of a training job.
    **Constraints**: This parameter is mandatory when an old-version dataset is used, that is, **service_type** is not **V3**.
    **Range**: N/A
  items.[N].algorithm.inputs.[N].remote.dataset.obs_url
    string    **Definition**: OBS URL of the dataset for a training job. It is automatically parsed by ModelArts based on the dataset ID and dataset version ID. For example, **/usr/data/**.
    **Range**: N/A
  items.[N].algorithm.inputs.[N].remote.dataset.service_type
    string    **Definition**: Dataset service type.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **V3** indicates that a dataset provided by the asset service is used. Other values indicate that an old-version dataset is used.
  items.[N].algorithm.inputs.[N].remote.dataset.name
    string    **Definition**: Dataset name of a training job.
    **Range**: N/A
  items.[N].algorithm.inputs.[N].remote.obs.obs_url
    string    **Definition**: OBS URL of the dataset for a training job, For example, **/usr/data/**.
    **Range**: N/A
  items.[N].algorithm.inputs.[N].remote_constraint.[N].data_type
    string    **Definition**: Data input type, including the data storage location and dataset.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].algorithm.inputs.[N].remote_constraint.[N].attributes
    string    **Definition**: Related attributes.
    **Constraints**: N/A
    **Range**:
    If the input is a dataset:
      - **data_format**: data format
      - **data_segmentation**: data segmentation method
      - **dataset_type**: data labeling type
    
    **Default Value**: N/A
  items.[N].algorithm.outputs.[N].name
    string    **Definition**: Name of the data output channel.
    **Range**: N/A
  items.[N].algorithm.outputs.[N].description
    string    **Definition**: Description of the data output channel.
    **Range**: N/A
  items.[N].algorithm.outputs.[N].local_dir
    string    **Definition**: Local path of the container to which the data output channels are mapped.
    **Range**: N/A
  items.[N].algorithm.outputs.[N].access_method
    string    **Definition**: Access method of the input data channel path (**local_dir**).
    **Range**:
    - **parameter**: hyperparameters
    - **env**: environment variables
  items.[N].algorithm.outputs.[N].remote.obs.obs_url
    string    **Definition**: Path of the data output to OBS.
    **Range**: N/A
  items.[N].algorithm.engine.engine_id
    string    **Definition**: Engine ID selected for a training job.
    **Range**: N/A
  items.[N].algorithm.engine.engine_name
    string    **Definition**: Engine name selected for a training job.
    **Range**: N/A
  items.[N].algorithm.engine.engine_version
    string    **Definition**: Engine version selected for a training job.
    **Range**: N/A
  items.[N].algorithm.engine.image_url
    string    **Definition**: Custom image URL selected for a training job. The URL is obtained from SWR.
    **Range**: N/A
  items.[N].algorithm.engine.install_sys_packages
    boolean    **Definition**: Specifies whether to install the MoXing version specified by the training platform.
    **Range**:
    - **true**: yes
    - **false**: no
  items.[N].algorithm.engine.image_repo_id
    string    **Description**: SWR enterprise repository instance ID. This parameter must be specified when using an enterprise repository image.
    **Range**: N/A.
  items.[N].algorithm.local_code_dir
    string    Local directory of the training container to which the algorithm code directory is downloaded. The rules are as follows:
    - The directory must be under **/home**.
    - In v1 compatibility mode, the current field does not take effect.
    - When **code_dir** is prefixed with **file://**, the current field does not take effect.
  items.[N].algorithm.working_dir
    string    Work directory where an algorithm is executed. Note that this parameter does not take effect in v1 compatibility mode.
  items.[N].algorithm.environments.[N].{*}
    string    -
  items.[N].algorithm.summary.log_type
    string    **Definition**: Visualization log type of a training job. After this parameter is configured, the training job can be used as the data source of a visualization job.
    **Range**:
    - **tensorboard**: Logs of the TensorBoard visualization tool type.
    - **mindstudio-insight**: Logs of the MindStudio Insight visualization tool type.
  items.[N].algorithm.summary.log_dir.pfs.pfs_path
    string    **Definition**: URL of the OBS parallel file system.
    **Range**: N/A
  items.[N].algorithm.summary.data_sources.[N].job.job_id
    string    **Definition**: ID of a training job.
    **Range**: N/A
  items.[N].tasks.[N].role
    string    Task role. This function is not supported currently.
  items.[N].tasks.[N].algorithm.code_dir
    string    Absolute path of the directory where the algorithm boot file is stored.
  items.[N].tasks.[N].algorithm.boot_file
    string    Absolute path of the algorithm boot file.
  items.[N].tasks.[N].algorithm.inputs.name
    string    Name of the data input channel.
  items.[N].tasks.[N].algorithm.inputs.local_dir
    string    Local path of the container to which the data input and output channels are mapped.
  items.[N].tasks.[N].algorithm.inputs.remote.obs.obs_url
    string    OBS URL to which data is exported.
  items.[N].tasks.[N].algorithm.outputs.name
    string    Name of the data output channel.
  items.[N].tasks.[N].algorithm.outputs.local_dir
    string    Local directory of the container to which the data output channel is mapped.
  items.[N].tasks.[N].algorithm.outputs.remote.obs.obs_url
    string    OBS URL to which data is exported.
  items.[N].tasks.[N].algorithm.outputs.mode
    string    Data transmission mode. The default value is **upload_periodically**.
  items.[N].tasks.[N].algorithm.outputs.period
    string    Data transmission period. The default value is **30s**.
  items.[N].tasks.[N].algorithm.engine.engine_id
    string    Engine ID, for example, **caffe-1.0.0-python2.7**.
  items.[N].tasks.[N].algorithm.engine.engine_name
    string    Engine name, for example, **Caffe**.
  items.[N].tasks.[N].algorithm.engine.engine_version
    string    Engine version. Engines with the same name have multiple versions, for example, **Caffe-1.0.0-python2.7** of Python 2.7.
  items.[N].tasks.[N].algorithm.engine.v1_compatible
    boolean    Whether the v1 compatibility mode is used.
  items.[N].tasks.[N].algorithm.engine.run_user
    string    User UID started by default by the engine.
  items.[N].tasks.[N].algorithm.engine.image_url
    string    Custom image URL selected for an algorithm.
  items.[N].tasks.[N].algorithm.local_code_dir
    string    Local directory of the training container to which the algorithm code directory is downloaded. The rules are as follows:
    - The directory must be under **/home**.
    - In v1 compatibility mode, the current field does not take effect.
    - When **code_dir** is prefixed with **file://**, the current field does not take effect.
  items.[N].tasks.[N].algorithm.working_dir
    string    Work directory where an algorithm is executed. Note that this parameter does not take effect in v1 compatibility mode.
  items.[N].tasks.[N].algorithm.environments.{*}
    string    **Definition**: Environment variables related to a training job.
    **Range**: N/A
  items.[N].tasks.[N].task_resource.pool_id
    string    **Definition**: ID of the resource pool selected for a training job.
    **Range**: N/A
  items.[N].tasks.[N].task_resource.flavor_id
    string    ID of the resource flavor.
  items.[N].tasks.[N].task_resource.flavor_name
    string    Name of the resource flavor.
  items.[N].tasks.[N].task_resource.max_num
    integer    Maximum number of nodes in a resource flavor.
  items.[N].tasks.[N].task_resource.flavor_type
    string    Resource flavor type. Options:
    - **CPU**
    - **GPU**
    - [**Ascend**](tag:hc,hk,fcs_super)
  items.[N].tasks.[N].task_resource.billing.code
    string    **Definition**: Billing code.
    **Range**: N/A
  items.[N].tasks.[N].task_resource.billing.unit_num
    integer    **Definition**: Billing unit.
    **Range**: N/A
  items.[N].tasks.[N].task_resource.flavor_info.max_num
    integer    Maximum number of nodes that can be selected. The value **1** indicates that the distributed mode is not supported.
  items.[N].tasks.[N].task_resource.flavor_info.cpu.arch
    string    CPU architecture.
  items.[N].tasks.[N].task_resource.flavor_info.cpu.core_num
    integer    Number of cores.
  items.[N].tasks.[N].task_resource.flavor_info.gpu.unit_num
    integer    Number of GPUs.
  items.[N].tasks.[N].task_resource.flavor_info.gpu.product_name
    string    Product name.
  items.[N].tasks.[N].task_resource.flavor_info.gpu.memory
    string    Memory.
  items.[N].tasks.[N].task_resource.flavor_info.npu.unit_num
    string    Number of NPUs.
  items.[N].tasks.[N].task_resource.flavor_info.npu.product_name
    string    Product name.
  items.[N].tasks.[N].task_resource.flavor_info.npu.memory
    string    Memory.
  items.[N].tasks.[N].task_resource.flavor_info.memory.size
    integer    Memory size.
  items.[N].tasks.[N].task_resource.flavor_info.memory.unit
    string    Number of memory units.
  items.[N].tasks.[N].task_resource.flavor_info.disk.size
    integer    Disk size.
  items.[N].tasks.[N].task_resource.flavor_info.disk.unit
    string    Unit of the disk size.
  items.[N].tasks.[N].task_resource.attributes.{*}
    string    Other specification attributes.
  items.[N].tasks.[N].log_export_path.obs_url
    string    **Definition**: OBS path for storing training job logs.
  items.[N].spec.resource.policy
    string    **Definition**: Resource flavor mode of a training job.
    **Range**:
    - **regular**: standard mode
  items.[N].spec.resource.flavor_id
    string    **Definition**: ID of the resource flavor of a training job.
    **Range**: The **flavor_id** parameter cannot be specified for a dedicated resource pool of CPU specifications. The options for dedicated resource pools with GPU/Ascend specifications are as follows:
    - **modelarts.pool.visual.xlarge** (1 PU)
    - **modelarts.pool.visual.2xlarge** (2 PUs)
    - **modelarts.pool.visual.4xlarge** (4 PUs)
    - **modelarts.pool.visual.8xlarge** (8 PUs)
  items.[N].spec.resource.flavor_name
    string    **Definition**: Read-only flavor name returned by ModelArts when **flavor_id** is used.
    **Range**: N/A
  items.[N].spec.resource.node_count
    integer    **Definition**: Number of resource replicas selected for a training job.
    **Range**: N/A
  items.[N].spec.resource.pool_id
    string    **Definition**: ID of the resource pool selected for a training job.
    **Range**: N/A
  items.[N].spec.resource.pool_name
    string    **Parameter Description**: Name of the resource pool selected for the training job.
    **Value Range**: None.
  items.[N].spec.resource.pool_group_id
    string    **Definition**: ID of the resource pool federation selected for a training job.
    **Range**: N/A
  items.[N].spec.resource.flavor_detail.flavor_type
    string    Resource flavor type. The options are as follows:
    - **CPU**
    - **GPU**
    - [**Ascend**](tag:hc,hk,fcs_super)
  items.[N].spec.resource.flavor_detail.billing.code
    string    **Definition**: Billing code.
    **Range**: N/A
  items.[N].spec.resource.flavor_detail.billing.unit_num
    integer    **Definition**: Billing unit.
    **Range**: N/A
  items.[N].spec.resource.flavor_detail.flavor_info.max_num
    integer    Maximum number of nodes that can be selected. The value **1** indicates that the distributed mode is not supported.
  items.[N].spec.resource.flavor_detail.flavor_info.cpu.arch
    string    CPU architecture.
  items.[N].spec.resource.flavor_detail.flavor_info.cpu.core_num
    integer    Number of cores.
  items.[N].spec.resource.flavor_detail.flavor_info.gpu.unit_num
    integer    Number of GPUs.
  items.[N].spec.resource.flavor_detail.flavor_info.gpu.product_name
    string    Product name.
  items.[N].spec.resource.flavor_detail.flavor_info.gpu.memory
    string    Memory.
  items.[N].spec.resource.flavor_detail.flavor_info.npu.unit_num
    string    Number of NPUs.
  items.[N].spec.resource.flavor_detail.flavor_info.npu.product_name
    string    Product name.
  items.[N].spec.resource.flavor_detail.flavor_info.npu.memory
    string    Memory.
  items.[N].spec.resource.flavor_detail.flavor_info.memory.size
    integer    Memory size.
  items.[N].spec.resource.flavor_detail.flavor_info.memory.unit
    string    Number of memory units.
  items.[N].spec.resource.flavor_detail.flavor_info.disk.size
    string    Disk size.
  items.[N].spec.resource.flavor_detail.flavor_info.disk.unit
    string    Unit of the disk size, which is GB generally.
  items.[N].spec.resource.main_container_allocated_resources.cpu_arch
    string    **Definition**: CPU architecture.
    **Range**: N/A
  items.[N].spec.resource.main_container_allocated_resources.cpu_core_num
    number    **Definition**: Number of cores.
    **Range**: N/A
  items.[N].spec.resource.main_container_allocated_resources.mem_size
    number    **Definition**: Memory information.
    **Range**: N/A
  items.[N].spec.resource.main_container_allocated_resources.accelerator_num
    number    **Definition**: Number of accelerator cards.
    **Range**: N/A
  items.[N].spec.resource.main_container_allocated_resources.accelerator_type
    string    **Definition**: Type of accelerator cards. For example, ascend-d910b and ascend-snt9c.
    **Range**: N/A
  items.[N].spec.resource.main_container_customized_flavor.cpu_core_num
    number    **Definition**: Number of CPU cores.
    **Range**: greater than 0
  items.[N].spec.resource.main_container_customized_flavor.mem_size
    number    **Definition**: Memory size.
    **Range**: greater than 0
  items.[N].spec.resource.main_container_customized_flavor.accelerator_num
    number    **Definition**: Number of accelerator cards.
    **Range**: greater than or equal to 0
  items.[N].spec.volumes.[N].nfs.nfs_server_path
    string    **Definition**: NFS server path, for example, **10.10.10.10:/example/path**.
    **Range**: N/A
  items.[N].spec.volumes.[N].nfs.local_path
    string    **Definition**: Path for attaching volumes to the training container, for example, **/example/path**.
    **Range**: N/A
  items.[N].spec.volumes.[N].nfs.read_only
    boolean    **Definition**: Specifies whether the disks attached to the container in NFS mode are read-only.
    **Range**:
    - **true**: read only
    - **false**: non-read-only
  items.[N].spec.log_export_path.obs_url
    string    **Definition**: OBS path for storing training job logs, for example, **obs://example/path**.
    **Range**: N/A
  items.[N].spec.log_export_path.host_path
    string    **Definition**: Path of the host where training job logs are stored, for example, **/example/path**.
    **Range**: N/A
  items.[N].spec.schedule_policy.required_affinity.affinity_type
    string    **Definition**: Affinity scheduling policy.
    **Range**:
    - **cabinet**: strong cabinet scheduling
    - **hyperinstance**: supernode affinity scheduling
  items.[N].spec.schedule_policy.required_affinity.job_level
    string    **Definition**: Overall network topology constraints of a job.
    **Constraints**: This parameter is valid only when **affinity_type** is set to **networkTopology**. The system schedules all tasks of a job to a node group whose level is no higher than **job_level**.
    When a user delivers a training job to the supernode resource pool, if the overall network topology constraints of the job are not set, the system sets the value to **cluster** by default.
    **Range**
    - **cluster**: resource pool
    - **hyperinstanceGroup**: supernode
    
    **Default Value**: **cluster**
  items.[N].spec.schedule_policy.required_affinity.affinity_group_size
    integer    **Definition**: Size of an affinity group.
    **Range**: N/A
  items.[N].spec.schedule_policy.required_affinity.affinity_group_level
    string    **Definition**: Network topology constraints of an affinity group.
    **Constraints**: This parameter is valid only when **affinity_type** is set to **networkTopology**. The system schedules the affinity group consisting of **affinity_group_size** tasks to a node group whose level is not higher than **affinity_group_level**.
    When a user delivers a training job to the supernode resource pool, if the network topology constraints of the affinity group are not set, the system sets the value to **hyperinstanceGroup** by default.
    **Range**
    - **hyperinstance**: supernode
    - **slice**: cabinet
    
    **Default Value**: **hyperinstanceGroup**
  items.[N].spec.schedule_policy.priority
    integer    **Definition**: Priority of a training job.
    **Range**: **0** to **3**
  items.[N].spec.schedule_policy.preemptible
    boolean    **Definition**: Whether the resource can be preempted.
    **Range**:
    - **true**: The resource can be preempted.
    - **false**: The resource cannot be preempted.
  items.[N].spec.custom_metrics.[N].exec.command.[N]
    array<string>    **Definition**: Metrics are collected in CLI mode.
    **Range**: N/A.
  items.[N].spec.custom_metrics.[N].http_get.path
    string    **Definition**: URL for obtaining metrics over HTTP. Both the URL and the port below must either be configured together or remain empty.
    **Range**: N/A
  items.[N].spec.custom_metrics.[N].http_get.port
    integer    **Definition**: Port for obtaining metrics over HTTP. This parameter and the URL above must be set or left blank at the same time.
    **Range**: N/A
  items.[N].spec.output_model.obs.obs_path
    string    **Definition**: OBS path for storing custom training jobs, for example, **obs://example/path**.
    **Range**: N/A
  items.[N].spec.output_model.obs.local_path
    string    **Definition**: Path of the host where custom training jobs are stored, for example, **/example/path**.
    **Range**: N/A
  items.[N].spec.asset_model.id
    string    **Definition**: Model ID.
    **Range**: N/A
  items.[N].spec.asset_model.name
    string    **Definition**: Model name.
    **Range**: N/A
  items.[N].spec.asset_model.code
    string    **Definition**: Model name.
    **Range**: N/A
  items.[N].spec.asset_model.version
    string    **Definition**: Model version.
    **Range**: N/A
  items.[N].spec.asset_model.location
    string    **Definition**: Model address.
    **Range**: N/A
  items.[N].spec.asset_model.desc
    string    **Definition**: Model description.
    **Range**: N/A
  items.[N].spec.asset_model.series
    string    **Definition**: Model brand.
    **Range**: N/A
  items.[N].spec.asset_model.type
    string    **Definition**: Model type.
    **Range**: N/A
  items.[N].endpoints.ssh.key_pair_names.[N]
    array<string>    Specifies the SSH key pair name, which can be created and viewed on the “ Key Pair page of the ECS console.
  items.[N].endpoints.ssh.task_urls.[N].task
    string    ID of a training job.
  items.[N].endpoints.ssh.task_urls.[N].url
    string    SSH connection address of a training job.
  items.[N].endpoints.jupyter_lab.url
    string    JupyterLab address of a training job.
  items.[N].endpoints.jupyter_lab.token
    string    JupyterLab token of a training job.
  items.[N].endpoints.tensorboard.url
    string    **Definition**: TensorBoard address of a training job.
    **Range**: N/A
  items.[N].endpoints.tensorboard.token
    string    **Definition**: TensorBoard token of a training job.
    **Range**: N/A
  items.[N].endpoints.mindstudio_insight.url
    string    **Definition**: MindStudio Insight address of a training job.
    **Range**: N/A
  items.[N].endpoints.mindstudio_insight.token
    string    **Definition**: MindStudio Insight token of a training job.
    **Range**: N/A
  items.[N].ftjob_config.ft_job_uuid
    string    Model ID
  items.[N].ftjob_config.ft_train_type
    string    Model training type
  items.[N].ftjob_config.model_type
    string    Model type
  items.[N].ftjob_config.train_output_path
    string    Output path of a training job
  items.[N].ftjob_config.train_process
    number    Output path of job training
  items.[N].ftjob_config.checkpoint_id
    string    Breakpoint ID
  items.[N].ftjob_config.task_env.envs.[N].label
    string    Label
  items.[N].ftjob_config.task_env.envs.[N].des
    string    Description
  items.[N].ftjob_config.task_env.envs.[N].env_name
    string    Environment variable name
  items.[N].ftjob_config.task_env.envs.[N].env_type
    string    Environment variable type
  items.[N].ftjob_config.task_env.envs.[N].value
    string    Environment variable value
  items.[N].ftjob_config.task_env.envs.[N].modifiable
    boolean    Whether the environment variable can be modified
  items.[N].ftjob_config.task_env.envs.[N].displayable
    boolean    Whether the environment variable is displayed
  items.[N].ftjob_config.task_env.envs.[N].used_steps.[N]
    array<string>    Environment variable usage phase
  items.[N].ftjob_config.checkpoint_config.checkpoint_id
    string    Breakpoint ID
  items.[N].ftjob_config.checkpoint_config.save_checkpoints_max
    integer    Number of steps saved for the resumable training task.
    **0**: disabled, **-1**: automatically unlimited
  items.[N].ftjob_config.checkpoint_config.skipped_steps
    integer    Number of steps to be skipped. **0** indicates that no step is skipped.
  items.[N].ftjob_config.checkpoint_config.restore_training
    integer    Whether the task is a resumable training task.
    **0**: non-resumable training, **1**: resumable training
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ai_project": "default-ai-project",
  "count": 1,
  "group_by": "",
  "items": [
    {
      "algorithm": {
        "boot_file": "obs://test-crq/economic_test/py_minist/minist_common.py",
        "code_dir": "obs://test-crq/economic_test/py_minist/",
        "engine": {
          "engine_id": "pytorch-cp36-1.4.0-v2",
          "engine_name": "PyTorch",
          "engine_version": "PyTorch-1.4.0-python3.6-v2"
        },
        "inputs": [
          {
            "local_dir": "/home/ma-user/modelarts/inputs/data_url_0",
            "name": "data_url",
            "remote": {
              "obs": {
                "obs_url": "/test-crq/data/py_minist/"
              }
            }
          }
        ],
        "outputs": [
          {
            "local_dir": "/home/ma-user/modelarts/outputs/train_url_0",
            "name": "train_url",
            "remote": {
              "obs": {
                "obs_url": "/test-crq/train_output/"
              }
            }
          }
        ]
      },
      "kind": "job",
      "metadata": {
        "create_time": 1636447346315,
        "description": "",
        "id": "3faf5c03-aaa1-4cbe-879d-24b05d997347",
        "name": "trainjob--py14_mem06-byd-108",
        "user_name": "ei_modelarts_q00357245_01",
        "workspace_id": "0"
      },
      "spec": {
        "resource": {
          "flavor_detail": {
            "billing": {
              "code": "modelarts.vm.gpu.pnt1.eco",
              "unit_num": 1
            },
            "flavor_info": {
              "cpu": {
                "arch": "x86",
                "core_num": 8
              },
              "gpu": {
                "memory": "8GB",
                "product_name": "GP-Pnt1",
                "unit_num": 1
              },
              "memory": {
                "size": 64,
                "unit": "GB"
              }
            },
            "flavor_type": "GPU"
          },
          "flavor_id": "modelarts.vm.pnt1.large.eco",
          "flavor_name": "Computing GPU(Pnt1) instance",
          "node_count": 1,
          "policy": "economic"
        }
      },
      "status": {
        "duration": 0,
        "node_count_metrics": [
          [
            1636447746000,
            0
          ],
          [
            1636447755000,
            0
          ],
          [
            1636447756000,
            0
          ]
        ],
        "phase": "Abnormal",
        "secondary_phase": "CreateFailed",
        "start_time": 0,
        "tasks": [
          "worker-0"
        ]
      }
    }
  ],
  "limit": 1,
  "offset": 0,
  "order": "desc",
  "sort_by": "create_time",
  "total": 5059,
  "train_type": "job",
  "workspace_id": "0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
