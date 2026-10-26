# ShowFtDetail

The fine-tuning training job details query API is used to obtain detailed information about a specified training job on ModelArts. This API applies to the following scenario: when users need to view the running status and configuration information of a specific training job, they can use this API to obtain job details. The prerequisite for using this API is that the user knows the training job ID and has the permission to view job details. After the query operation is complete, the platform returns detailed information including the status, configuration, and logs of the training job. If the training job ID does not exist or the user does not have the permission, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/ft-detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
```

## Examples

```bash
hcloud ModelArts ShowFtDetail --cli-profile=profileName --project_id=value --training_job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  project_id
    string    Project ID.
  task_id
    string    Training job ID.
  task_name
    string    Training job name.
  task_desc
    string    Training job description.
  metadata.id
    string    **Definition**: Training job ID, which is generated and returned by ModelArts after a training job is created.
    **Range**: N/A
  metadata.name
    string    **Definition**: Name of a training job.
    **Range**: The value must contain 1 to 64 characters consisting of only digits, letters, underscores (_), and hyphens (-).
  metadata.workspace_id
    string    **Definition**: Workspace where a specified job is located.
    **Range**: N/A
  metadata.description
    string    **Definition**: Definition of a training job.
    **Range**: N/A
  metadata.create_time
    integer    **Definition**: Time when a training job was created, in milliseconds. The value is generated and returned by ModelArts after a training job is created.
    **Range**: N/A
  metadata.user_name
    string    **Definition**: Username for creating a training job. The username is generated and returned by ModelArts after a training job is created.
    **Range**: N/A
  metadata.annotations.{*}
    string    **Definition**: Advanced functions of a training job.
  metadata.training_experiment_reference.name
    string    **Parameter Explanation**: Experiment name. 
    **Constraints and Limitations**: Maximum length of 64 characters. Special characters are not supported.
    **Value Range**: N/A.
    **Default Value**: N/A.
  metadata.training_experiment_reference.id
    string    **Parameter Explanation**: Experiment ID.
    **Value Range**: N/A.
  metadata.training_experiment_reference.serial_number
    string    **Parameter Explanation**: The sequence number of the current training job within its associated training experiment.
    **Constraints and Limitations**: N/A.
    **Value Range**: N/A.
    **Default Value**: Defaults to 0.
  spec.resource.policy
    string    **Definition**: Resource flavor mode of a training job.
    **Range**:
    - **regular**: standard mode
  spec.resource.flavor_id
    string    **Definition**: ID of the resource flavor of a training job.
    **Range**: The **flavor_id** parameter cannot be specified for a dedicated resource pool of CPU specifications. The options for dedicated resource pools with GPU/Ascend specifications are as follows:
    - **modelarts.pool.visual.xlarge** (1 PU)
    - **modelarts.pool.visual.2xlarge** (2 PUs)
    - **modelarts.pool.visual.4xlarge** (4 PUs)
    - **modelarts.pool.visual.8xlarge** (8 PUs)
  spec.resource.flavor_name
    string    **Definition**: Read-only flavor name returned by ModelArts when **flavor_id** is used.
    **Range**: N/A
  spec.resource.node_count
    integer    **Definition**: Number of resource replicas selected for a training job.
    **Range**: N/A
  spec.resource.pool_id
    string    **Definition**: ID of the resource pool selected for a training job.
    **Range**: N/A
  spec.resource.pool_name
    string    **Parameter Description**: Name of the resource pool selected for the training job.
    **Value Range**: None.
  spec.resource.pool_group_id
    string    **Definition**: ID of the resource pool federation selected for a training job.
    **Range**: N/A
  spec.resource.flavor_detail.flavor_type
    string    Resource flavor type. The options are as follows:
    - **CPU**
    - **GPU**
    - [**Ascend**](tag:hc,hk,fcs_super)
  spec.resource.flavor_detail.billing.code
    string    **Definition**: Billing code.
    **Range**: N/A
  spec.resource.flavor_detail.billing.unit_num
    integer    **Definition**: Billing unit.
    **Range**: N/A
  spec.resource.flavor_detail.flavor_info.max_num
    integer    Maximum number of nodes that can be selected. The value **1** indicates that the distributed mode is not supported.
  spec.resource.flavor_detail.flavor_info.cpu.arch
    string    CPU architecture.
  spec.resource.flavor_detail.flavor_info.cpu.core_num
    integer    Number of cores.
  spec.resource.flavor_detail.flavor_info.gpu.unit_num
    integer    Number of GPUs.
  spec.resource.flavor_detail.flavor_info.gpu.product_name
    string    Product name.
  spec.resource.flavor_detail.flavor_info.gpu.memory
    string    Memory.
  spec.resource.flavor_detail.flavor_info.npu.unit_num
    string    Number of NPUs.
  spec.resource.flavor_detail.flavor_info.npu.product_name
    string    Product name.
  spec.resource.flavor_detail.flavor_info.npu.memory
    string    Memory.
  spec.resource.flavor_detail.flavor_info.memory.size
    integer    Memory size.
  spec.resource.flavor_detail.flavor_info.memory.unit
    string    Number of memory units.
  spec.resource.flavor_detail.flavor_info.disk.size
    string    Disk size.
  spec.resource.flavor_detail.flavor_info.disk.unit
    string    Unit of the disk size, which is GB generally.
  spec.resource.main_container_allocated_resources.cpu_arch
    string    **Definition**: CPU architecture.
    **Range**: N/A
  spec.resource.main_container_allocated_resources.cpu_core_num
    number    **Definition**: Number of cores.
    **Range**: N/A
  spec.resource.main_container_allocated_resources.mem_size
    number    **Definition**: Memory information.
    **Range**: N/A
  spec.resource.main_container_allocated_resources.accelerator_num
    number    **Definition**: Number of accelerator cards.
    **Range**: N/A
  spec.resource.main_container_allocated_resources.accelerator_type
    string    **Definition**: Type of accelerator cards. For example, ascend-d910b and ascend-snt9c.
    **Range**: N/A
  spec.resource.main_container_customized_flavor.cpu_core_num
    number    **Definition**: Number of CPU cores.
    **Range**: greater than 0
  spec.resource.main_container_customized_flavor.mem_size
    number    **Definition**: Memory size.
    **Range**: greater than 0
  spec.resource.main_container_customized_flavor.accelerator_num
    number    **Definition**: Number of accelerator cards.
    **Range**: greater than or equal to 0
  spec.volumes.[N].nfs.nfs_server_path
    string    **Definition**: NFS server path, for example, **10.10.10.10:/example/path**.
    **Range**: N/A
  spec.volumes.[N].nfs.local_path
    string    **Definition**: Path for attaching volumes to the training container, for example, **/example/path**.
    **Range**: N/A
  spec.volumes.[N].nfs.read_only
    boolean    **Definition**: Specifies whether the disks attached to the container in NFS mode are read-only.
    **Range**:
    - **true**: read only
    - **false**: non-read-only
  spec.log_export_path.obs_url
    string    **Definition**: OBS path for storing training job logs, for example, **obs://example/path**.
    **Range**: N/A
  spec.log_export_path.host_path
    string    **Definition**: Path of the host where training job logs are stored, for example, **/example/path**.
    **Range**: N/A
  spec.schedule_policy.required_affinity.affinity_type
    string    **Definition**: Affinity scheduling policy.
    **Range**:
    - **cabinet**: strong cabinet scheduling
    - **hyperinstance**: supernode affinity scheduling
  spec.schedule_policy.required_affinity.job_level
    string    **Definition**: Overall network topology constraints of a job.
    **Constraints**: This parameter is valid only when **affinity_type** is set to **networkTopology**. The system schedules all tasks of a job to a node group whose level is no higher than **job_level**.
    When a user delivers a training job to the supernode resource pool, if the overall network topology constraints of the job are not set, the system sets the value to **cluster** by default.
    **Range**
    - **cluster**: resource pool
    - **hyperinstanceGroup**: supernode
    
    **Default Value**: **cluster**
  spec.schedule_policy.required_affinity.affinity_group_size
    integer    **Definition**: Size of an affinity group.
    **Range**: N/A
  spec.schedule_policy.required_affinity.affinity_group_level
    string    **Definition**: Network topology constraints of an affinity group.
    **Constraints**: This parameter is valid only when **affinity_type** is set to **networkTopology**. The system schedules the affinity group consisting of **affinity_group_size** tasks to a node group whose level is not higher than **affinity_group_level**.
    When a user delivers a training job to the supernode resource pool, if the network topology constraints of the affinity group are not set, the system sets the value to **hyperinstanceGroup** by default.
    **Range**
    - **hyperinstance**: supernode
    - **slice**: cabinet
    
    **Default Value**: **hyperinstanceGroup**
  spec.schedule_policy.priority
    integer    **Definition**: Priority of a training job.
    **Range**: **0** to **3**
  spec.schedule_policy.preemptible
    boolean    **Definition**: Whether the resource can be preempted.
    **Range**:
    - **true**: The resource can be preempted.
    - **false**: The resource cannot be preempted.
  spec.custom_metrics.[N].exec.command.[N]
    array<string>    **Definition**: Metrics are collected in CLI mode.
    **Range**: N/A.
  spec.custom_metrics.[N].http_get.path
    string    **Definition**: URL for obtaining metrics over HTTP. Both the URL and the port below must either be configured together or remain empty.
    **Range**: N/A
  spec.custom_metrics.[N].http_get.port
    integer    **Definition**: Port for obtaining metrics over HTTP. This parameter and the URL above must be set or left blank at the same time.
    **Range**: N/A
  spec.output_model.obs.obs_path
    string    **Definition**: OBS path for storing custom training jobs, for example, **obs://example/path**.
    **Range**: N/A
  spec.output_model.obs.local_path
    string    **Definition**: Path of the host where custom training jobs are stored, for example, **/example/path**.
    **Range**: N/A
  spec.asset_model.id
    string    **Definition**: Model ID.
    **Range**: N/A
  spec.asset_model.name
    string    **Definition**: Model name.
    **Range**: N/A
  spec.asset_model.code
    string    **Definition**: Model name.
    **Range**: N/A
  spec.asset_model.version
    string    **Definition**: Model version.
    **Range**: N/A
  spec.asset_model.location
    string    **Definition**: Model address.
    **Range**: N/A
  spec.asset_model.desc
    string    **Definition**: Model description.
    **Range**: N/A
  spec.asset_model.series
    string    **Definition**: Model brand.
    **Range**: N/A
  spec.asset_model.type
    string    **Definition**: Model type.
    **Range**: N/A
  model_asset_id
    string    Model ID.
  model_type
    string    **Definition**: Model type. Options: TextGeneration|ImageUnderstanding, which are text generation and image understanding respectively.
    **Constraints**: None.
    **Value Range**: TextGeneration|ImageUnderstanding.
    **Default Value**: None.
  model_source
    string    Model source
  train_type
    string    **Definition**: Training type. Options: SFT (full fine-tuning), PRETRAIN (pre-training), LORA (LoRA fine-tuning), DPO (DPO reinforcement learning), RFT (RFT reinforcement learning).
    **Constraints**: None.
    **Value Range**: SFT (full fine-tuning), PRETRAIN (pre-training), LORA (LoRA fine-tuning), DPO (DPO reinforcement learning), RFT (RFT reinforcement learning).
    **Default Value**: SFT
  checkpoint_config
    string    Checkpoint resumption configuration.
  task_parameters
    string    Training task parameters.
  create_time
    integer    Creation time.
  update_time
    integer    Training job update time. This field is updated when the training job is modified or its status changes.
  train_process
    number    Training job progress.
  datasets_config.[N].dataset_name
    string    Training dataset name, obtained from the `name` field in the response body of the dataset list API.
  datasets_config.[N].dataset_source
    string    Dataset source. Options: datamng|OBS|DB, indicating Data Management|OBS|Database.
  datasets_config.[N].dataset_id
    string    Training dataset ID, obtained from the `dataset_id` field in the response body of the dataset list API.
  datasets_config.[N].split_ratio
    integer    Split ratio for training and validation datasets. This parameter is used when the model supports a validation set and the validation set comes from the selected training set. Value range: 1 to 50.
  datasets_config.[N].used_step
    string    Stage for using the dataset. Options: train|eval|test, indicating training|validation|testing.
  datasets_config.[N].dataset_proportion
    integer    Dataset proportion. Indicates the proportion of this dataset used for training.
  status.phase
    string    Level-1 status of a training job. The options are:
    - Creating: The gateway is being created.
    - Pending: waiting
    - Running
    - Failed: The task fails to be executed.
    - Completed: completed
    - Terminating: The task is being stopped.
    - Terminated: stopped
    - Abnormal: abnormal
  status.secondary_phase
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
  status.duration
    integer    Running duration of a training job, in milliseconds
  status.node_count_metrics.[N].[N]
    array<integer>    -
  status.tasks.[N]
    array<string>    Tasks of a training job.
  status.start_time
    integer    Start time of a training job. The value is in timestamp format.
  status.task_statuses.[N].task
    string    Task of a training job.
  status.task_statuses.[N].exit_code
    integer    Exit code of a training job task.
  status.task_statuses.[N].message
    string    Error message of a training job task.
  status.running_records.[N].start_at
    integer    Unix timestamp of the start time in the current running record, in seconds.
  status.running_records.[N].end_at
    integer    Unix timestamp of the end time in the current running record, in seconds.
  status.running_records.[N].xpu_start_at
    integer    **Definition**: Unix timestamp of the accelerator card startup time in the current running record, in seconds.
    **Range**: N/A
  status.running_records.[N].start_type
    string    Startup mode of the current running record.
    - **init_or_rescheduled**: This startup is the first running after scheduling, including the first startup and the running after scheduling recovery.
    - **restarted**: This startup is not the first running after scheduling but the running after a process restart.
  status.running_records.[N].end_reason
    string    Reason why the current running record ends.
  status.running_records.[N].end_related_task
    string    ID of the task worker that causes the end of the current running record, for example, **worker-0**.
  status.running_records.[N].end_recover
    string    Fault tolerance policy used after the current running record ends. The enums are as follows:
    - **npu_proc_restart**: NPU in-place hot recovery
    - **gpu_proc_restart**: GPU in-place hot recovery
    - **proc_restart**: Process in-place recovery
    - **pod_reschedule**: Pod-level rescheduling
    - **job_reschedule**: Job-level rescheduling
    - **job_reschedule_with_taint**: Isolated job-level rescheduling
  status.running_records.[N].end_recover_before_downgrade
    string    Tolerance policy used after the current running record ends and before the fault tolerance policy is degraded. The options are the same as those of **end_recover**.
  status.running_records.[N].recover_records.[N].recover_start_at
    integer    Unix timestamp of the start time of the fault tolerance policy, in seconds. The timestamp is also the fault occurrence time.
  status.running_records.[N].recover_records.[N].recover_end_at
    integer    Unix timestamp of the end time of the fault tolerance policy, in seconds.
  status.running_records.[N].recover_records.[N].recover
    string    Fault tolerance policy. Options:
    
    - **npu_step_retry**: step recomputation
    - **npu_proc_restart**: NPU in-place hot recovery
    - **proc_restart**: in-place process recovery
    - **pod_reschedule**: pod-level rescheduling
    - **job_reschedule**: job-level rescheduling
    - **job_reschedule_with_taint**: isolated job-level rescheduling
  status.running_records.[N].recover_records.[N].fault_scenario
    string    Fault scenario. Options:
    
    - **chip_fault**: chip fault
    - **node_fault**: node fault
    - **job_failed**: job exit upon a failure
    - **job_hanged**: job suspension
    - **job_subhealth**: job subhealth
    - **error_in_log**: log exception
  status.running_records.[N].recover_records.[N].reason
    string    Cause of the fault.
  status.running_records.[N].recover_records.[N].related_task
    string    ID of the task worker that causes the end of the current running record, for example, **worker-0**.
  status.running_records.[N].recover_records.[N].recover_result
    string    Execution result of the fault. Options:
    
    - **recovering**: executing
    - **success**: successful
    - **failed**: failed
    - **downgrade**: policy downgrade
  status.retention_time
    integer    **Parameter Description**: The duration for which the job has been retained.
    **Constraints**: This parameter is returned only when `reserved_time` is set during training job creation.
    **Value Range**: None.
    **Default Value**: None.
  status.task_ips.[N].task
    string    Task name, for example, worker-0.
  status.task_ips.[N].ip
    string    Task IP address.
  status.task_ips.[N].host_ip
    string    Host IP address.
    **Constraints**: This parameter is returned only for jobs running in dedicated resource pools. For jobs running in public resource pools, this parameter is empty.
  status.task_ips.[N].schedule_count
    integer    Number of times the current task has been scheduled. The default value is 1.
    The value increases in scenarios such as rescheduling and preemption.
  auto_publish_config
    string    Automatic publishing configuration.
  asset_code
    string    Model asset name
  asset_name
    string    Asset name
  asset_desc
    string    Model asset description
  asset_series
    string    Model series
  asset_version
    string    Asset version
  asset_type
    string    Asset type
  asset_source
    string    Asset source
  asset_group_id
    string    Asset group ID
  sub_asset_type
    string    Asset subtype
  category
    string    Asset category
  api_version
    string    Asset API version
  root_asset_id
    string    Root asset ID
  train_cost_time
    integer    Training job duration
  workspace_id
    string    Workspace name of the job
  user_id
    string    User ID
  user_name
    string    Username
  pool_type
    string    Resource pool type
  pool_id
    string    Resource pool ID
  pool_node_count
    string    Number of resource pool instances used
  flavor_id
    string    Resource flavor ID used
  priority
    integer    Priority
  training_info
    string    Estimated training duration
  train_output_path
    string    **Definition**: Training artifact output path, for example, obs://yyy/test/.
    **Constraints**: None.
    **Value Range**: None.
    **Default Value**: None.
  asset_capabilities.[N]
    array<string>    Model type trained
  continue_task.checkpoint_id
    string    Checkpoint ID
  continue_task.source_model_id
    string    Resumption task model ID
  continue_task.source_model_name
    string    Resumption task model name
  continue_task.epoch
    integer    Epoch.
  continue_task.steps
    integer    Step count.
  continue_task.is_best
    boolean    Whether it is the best
  continue_task.skipped_steps
    integer    Number of steps to skip. 0 indicates no skipping.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metadata": {
    "create_time": 1636447346315,
    "description": "",
    "id": "3faf5c03-aaa1-4cbe-879d-24b05d997347",
    "name": "trainjob--py14_mem06-108",
    "user_name": "",
    "workspace_id": "0"
  },
  "model_asset_id": "14f39822-d31a-4ef1-b990-b606fe99496b",
  "spec": {
    "custom_metrics": [
      {
        "exec": {
          "command": [
            "cat",
            "/a/b/c.prom"
          ]
        }
      },
      {
        "http_get": {
          "path": "/raw_text",
          "port": 10001
        }
      }
    ],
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
      "main_container_allocated_resources": {
        "accelerator_num": 1,
        "accelerator_type": "nvidia-v100-pcie32",
        "cpu_arch": "x86",
        "cpu_core_num": 5,
        "mem_size": 44
      },
      "node_count": 1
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
    "running_records": [
      {
        "end_at": 1701322341,
        "end_reason": "exit with 127",
        "end_recover": "job_reschedule",
        "end_recover_before_downgrade": "npu_proc_restart",
        "end_related_task": "worker-2",
        "start_at": 1701327093,
        "start_type": "init_or_rescheduled"
      },
      {
        "end_at": 1701325432,
        "end_reason": "job completed",
        "start_at": 1701323345,
        "start_type": "init_or_rescheduled"
      }
    ],
    "secondary_phase": "CreateFailed",
    "start_time": 0,
    "tasks": [
      "worker-0"
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.2755",
  "error_msg": "Job not found.",
  "error_solution": "Check whether the training job in the request is valid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
