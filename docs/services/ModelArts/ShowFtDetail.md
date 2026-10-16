# ShowFtDetail

查询精调训练作业详情接口用于获取ModelArts平台上指定训练作业的详细信息。
该接口适用于以下场景：当用户需要查看特定训练作业的运行状态和配置信息时，可以通过此接口获取作业详情。使用该接口的前提条件是用户已知训练作业ID，并具有查看作业详情的权限。查询操作完成后，平台将返回包含训练作业的状态、配置、日志等详细信息。若训练作业ID不存在或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/ft-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --training_job_id
    required    string    path    训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
```

## 请求示例

```bash
hcloud ModelArts ShowFtDetail --cli-profile=profileName --project_id=value --training_job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_id
    string    项目id。
  task_id
    string    训练任务id。
  task_name
    string    训练任务名称。
  task_desc
    string    训练任务描述信息。
  metadata.id
    string    **参数解释**：训练作业ID，创建成功后由ModelArts生成返回，无需填写。
    **取值范围**：不涉及。
  metadata.name
    string    **参数解释**：训练作业名称。
    **取值范围**：限制为1-64位只含数字、字母、下划线和中划线的名称。
  metadata.workspace_id
    string    **参数解释**：指定作业所处的工作空间。
    **取值范围**：不涉及。
  metadata.description
    string    **参数解释**：对训练作业的描述。
    **取值范围**：不涉及。
  metadata.create_time
    integer    **参数解释**：训练作业创建时间戳，单位为毫秒，创建成功后由ModelArts生成返回，无需填写。
    **取值范围**：不涉及。
  metadata.user_name
    string    **参数解释**：训练作业创建用户的用户名，创建成功后由ModelArts生成返回，无需填写。
    **取值范围**：不涉及。
  metadata.annotations.{*}
    string    **参数解释**：训练作业高级功能配置。
  metadata.training_experiment_reference.name
    string    **参数解释**：实验名称。
    **约束限制**：最大长度64，不支持特殊字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.training_experiment_reference.id
    string    **参数解释**：实验ID。
    **取值范围**：不涉及。
  metadata.training_experiment_reference.serial_number
    string    **参数解释**：当前训练作业在所属的训练实验中的序号。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：默认为0。
  spec.resource.policy
    string    **参数解释**：训练作业资源规格模式。
    **取值范围**：
    - regular：标准模式
  spec.resource.flavor_id
    string    **参数解释**：训练作业资源规格id。
    **取值范围**：CPU规格专属资源池不支持指定flavor_id。GPU/Ascend规格专属资源池可选取值如下：
    - modelarts.pool.visual.xlarge（1卡）
    - modelarts.pool.visual.2xlarge（2卡）
    - modelarts.pool.visual.4xlarge（4卡）
    - modelarts.pool.visual.8xlarge（8卡）
  spec.resource.flavor_name
    string    **参数解释**：使用flavor_id时，由ModelArts返回的只读规格名称。
    **取值范围**：不涉及。
  spec.resource.node_count
    integer    **参数解释**：训练作业选择的资源副本数。
    **取值范围**：不涉及。
  spec.resource.pool_id
    string    **参数解释**：训练作业选择的资源池ID。
    **取值范围**：不涉及。
  spec.resource.pool_group_id
    string    **参数解释**：训练作业选择的资源池联邦ID。
    **取值范围**：不涉及。
  spec.resource.flavor_detail.flavor_type
    string    资源规格的类型。可选值如下：
    - CPU
    - GPU
    - [Ascend](tag:hc,hk,fcs_super)
  spec.resource.flavor_detail.billing.code
    string    **参数解释**：计费码。
    **取值范围**：不涉及。
  spec.resource.flavor_detail.billing.unit_num
    integer    **参数解释**：计费单元。
    **取值范围**：不涉及。
  spec.resource.flavor_detail.flavor_info.max_num
    integer    可以选择的最大节点数量（max_num，为1代表不支持分布式）。
  spec.resource.flavor_detail.flavor_info.cpu.arch
    string    cpu架构。
  spec.resource.flavor_detail.flavor_info.cpu.core_num
    integer    核数。
  spec.resource.flavor_detail.flavor_info.gpu.unit_num
    integer    gpu卡数。
  spec.resource.flavor_detail.flavor_info.gpu.product_name
    string    产品名。
  spec.resource.flavor_detail.flavor_info.gpu.memory
    string    内存。
  spec.resource.flavor_detail.flavor_info.npu.unit_num
    string    npu卡数。
  spec.resource.flavor_detail.flavor_info.npu.product_name
    string    产品名。
  spec.resource.flavor_detail.flavor_info.npu.memory
    string    内存。
  spec.resource.flavor_detail.flavor_info.memory.size
    integer    内存大小。
  spec.resource.flavor_detail.flavor_info.memory.unit
    string    内存单元数。
  spec.resource.flavor_detail.flavor_info.disk.size
    string    磁盘大小。
  spec.resource.flavor_detail.flavor_info.disk.unit
    string    磁盘大小单位，一般为GB。
  spec.resource.main_container_allocated_resources.cpu_arch
    string    **参数解释**： cpu架构。
    **取值范围**： 不涉及。
  spec.resource.main_container_allocated_resources.cpu_core_num
    number    **参数解释**： 核数。
    **取值范围**： 不涉及。
  spec.resource.main_container_allocated_resources.mem_size
    number    **参数解释**： 内存信息。
    **取值范围**： 不涉及。
  spec.resource.main_container_allocated_resources.accelerator_num
    number    **参数解释**： 加速卡卡数。
    **取值范围**： 不涉及。
  spec.resource.main_container_allocated_resources.accelerator_type
    string    **参数解释**： 加速卡类型。如：ascend-Snt9b，ascend-snt9c等
    **取值范围**： 不涉及。
  spec.resource.main_container_customized_flavor.cpu_core_num
    number    **参数解释**：cpu核数。
    **取值范围**：大于零。
  spec.resource.main_container_customized_flavor.mem_size
    number    **参数解释**：内存大小。
    **取值范围**：大于零。
  spec.resource.main_container_customized_flavor.accelerator_num
    number    **参数解释**：加速卡卡数。
    **取值范围**：大于等于零。
  spec.volumes.[N].nfs.nfs_server_path
    string    **参数解释**：nfs服务端路径，如：“10.10.10.10:/example/path”。
    **取值范围**：不涉及。
  spec.volumes.[N].nfs.local_path
    string    **参数解释**：挂载到训练容器中的路径，如：“/example/path”。
    **取值范围**：不涉及。
  spec.volumes.[N].nfs.read_only
    boolean    **参数解释**：nfs挂载卷在容器中是否只读。
    **取值范围**：
    - true：只读
    - false：非只读
  spec.log_export_path.obs_url
    string    **参数解释**：训练作业日志保存的OBS地址，如：“obs://example/path”。
    **取值范围**：不涉及。
  spec.log_export_path.host_path
    string    **参数解释**：训练作业日志保存的宿主机的路径，如：“/example/path”。
    **取值范围**：不涉及。
  spec.schedule_policy.required_affinity.affinity_type
    string    **参数解释**：亲和调度策略。
    **取值范围**：
    - cabinet：强整柜调度
    - hyperinstance：超节点亲和调度
  spec.schedule_policy.required_affinity.job_level
    string    **参数解释**：作业整体的网络拓扑约束。
    **约束限制**：affinity_type为networkTopology时有效，系统会将作业的所有task调度至不高于job_level层的节点组中。
    用户向超节点资源池投递训练作业，如果未设置作业整体的网络拓扑约束，系统会默认赋值为cluster。
    **取值范围**：
    - cluster：资源池级
    - hyperinstanceGroup: 超节点级
    
    **默认取值**：默认值cluster。
  spec.schedule_policy.required_affinity.affinity_group_size
    integer    **参数解释**：亲和组大小。
    **取值范围**：不涉及。
  spec.schedule_policy.required_affinity.affinity_group_level
    string    **参数解释**：亲和组的网络拓扑约束。
    **约束限制**：affinity_type为networkTopology时有效，系统会将affinity_group_size个task组成的亲和组调度至不高于affinity_group_level层的节点组中。
    用户向超节点资源池投递训练作业，如果未设置亲和组的网络拓扑约束，系统会默认赋值为hyperinstanceGroup。
    **取值范围**：
    - hyperinstance：超节点级
    - slice: 柜级
    
    **默认取值**：默认值hyperinstanceGroup。
  spec.schedule_policy.priority
    integer    **参数解释**：训练作业优先级。
    **取值范围**：0-3
  spec.schedule_policy.preemptible
    boolean    **参数解释**：是否可以被抢占。
    **取值范围**：
    - true：可以被抢占
    - false：不可以被抢占
  spec.custom_metrics.[N].exec.command.[N]
    array<string>    **参数解释**： 命令行方式采集指标。
    **取值范围**： 不涉及。
  spec.custom_metrics.[N].http_get.path
    string    **参数解释**： http获取指标的url路径，与下面的端口必须同时填或者不填。
    **取值范围**： 不涉及。
  spec.custom_metrics.[N].http_get.port
    integer    **参数解释**： http获取指标的端口，与上面的url路径必须同时填或者不填。
    **取值范围**： 不涉及。
  spec.output_model.obs.obs_path
    string    **参数解释**：自定义训练作业产物保存的OBS地址，如：“obs://example/path”。
    **取值范围**：不涉及。
  spec.output_model.obs.local_path
    string    **参数解释**：自定义训练作业产物保存的宿主机的路径，如：“/example/path”。
    **取值范围**：不涉及。
  spec.asset_model.id
    string    **参数解释**：模型id。
    **取值范围**：不涉及。
  spec.asset_model.name
    string    **参数解释**：模型名称。
    **取值范围**：不涉及。
  spec.asset_model.code
    string    **参数解释**：模型名称。
    **取值范围**：不涉及。
  spec.asset_model.version
    string    **参数解释**：模型发布版本。
    **取值范围**：不涉及。
  spec.asset_model.location
    string    **参数解释**：模型发布地址。
    **取值范围**：不涉及。
  spec.asset_model.desc
    string    **参数解释**：模型描述。
    **取值范围**：不涉及。
  spec.asset_model.series
    string    **参数解释**：模型品牌。
    **取值范围**：不涉及。
  spec.asset_model.type
    string    **参数解释**：模型类型。
    **取值范围**：不涉及。
  model_asset_id
    string    模型id。
  model_type
    string    **参数解释：**
    模型类型，取值为TextGeneration|ImageUnderstanding，依次为：文本生成、图像理解。
    **约束限制：**
    不涉及
    **取值范围：**
    TextGeneration|ImageUnderstanding
    **默认取值：**
    不涉及
  model_source
    string    模型来源
  train_type
    string    **参数解释：**
    训练类型，支持SFT（全量微调）、PRETRAIN（预训练）、LORA（lora微调）、DPO（dpo强化学习）、RFT（rft强化学习）。
    **约束限制：**
    不涉及
    **取值范围：**
    SFT（全量微调）、PRETRAIN（预训练）、LORA（lora微调）、DPO（dpo强化学习）、RFT（rft强化学习）
    默认取值：
    SFT
  checkpoint_config
    string    断点续训相关配置。
  task_parameters
    string    训练任参数信息。
  create_time
    integer    创建时间。
  update_time
    integer    训练任务更新时间，当修改、或者训练任务状态发生变化时进行更新。
  train_process
    number    训练任务进度。
  datasets_config.[N].dataset_name
    string    训练数据集名称，取自数据集列表接口响应体name。
  datasets_config.[N].dataset_source
    string    所使用的数据集来源，取值datamng|OBS|DB,分别表示来自于数据工程|OBS|数据库
  datasets_config.[N].dataset_id
    string    训练数据集id，取自数据集列表接口响应体dataset_id。
  datasets_config.[N].split_ratio
    integer    训练、验证数据集分割比率，当该模型支持验证集且验证集来自选择的训练集时使用，取值大于等于1，小于等于50。
  datasets_config.[N].used_step
    string    数据集使用的阶段，取值为train|eval|test，分别表示该数据集用于训练|验证|测试。
  datasets_config.[N].dataset_proportion
    integer    数据集配比比率，表示使用多少比率的该数据集进行训练。
  status.phase
    string    训练作业一级状态。可选值如下：
    - Creating：创建中
    - Pending：等待中
    - Running：运行中
    - Failed：运行失败
    - Completed：已完成
    - Terminating：停止中
    - Terminated：已停止
    - Abnormal：异常
  status.secondary_phase
    string    训练作业二级状态为内部详细状态，可能会增加、修改、删除，不建议依赖。可选值如下：
    - Creating：创建中
    - Queuing：排队中
    - Running：运行中
    - Failed：运行失败
    - Completed：已完成
    - Terminating：停止中
    - Terminated：已停止
    - CreateFailed：创建失败
    - TerminatedFailed：停止失败
    - Unknown：未知状态
    - Lost：异常
  status.duration
    integer    训练作业运行时长，单位为毫秒。
  status.node_count_metrics.[N].[N]
    array<integer>    -
  status.tasks.[N]
    array<string>    训练作业子任务名称。
  status.start_time
    integer    训练作业开始时间，格式为时间戳。
  status.task_statuses.[N].task
    string    训练作业子任务名称。
  status.task_statuses.[N].exit_code
    integer    训练作业子任务退出码。
  status.task_statuses.[N].message
    string    训练作业子任务错误消息。
  status.running_records.[N].start_at
    integer    本次运行开始时间的unix时间戳，单位为秒(s)。
  status.running_records.[N].end_at
    integer    本次运行结束时间的unix时间戳，单位为秒(s)。
  status.running_records.[N].xpu_start_at
    integer    **参数解释**：本次运行加速卡启动时间的unix时间戳，单位为秒(s)。
    **取值范围**：不涉及。
  status.running_records.[N].start_type
    string    本地运行的启动方式：
    - init_or_rescheduled：代表本次启动为被调度后的首次运行，包括初次启动及调度恢复后的运行。
    - restarted：代表本次启动非被调度后的首次运行，为进程重启后的运行。
  status.running_records.[N].end_reason
    string    本次运行结束原因。
  status.running_records.[N].end_related_task
    string    引发本次运行结束的task worker ID(如worker-0)。
  status.running_records.[N].end_recover
    string    本次运行结束后所采取的故障容忍策略，枚举值如下：
    - npu_proc_restart: NPU原地热恢复
    - gpu_proc_restart: GPU原地热恢复
    - proc_restart: 进程原地重启
    - pod_reschedule: Pod级重调度
    - job_reschedule: Job级重调度
    - job_reschedule_with_taint: 隔离式Job重调度
  status.running_records.[N].end_recover_before_downgrade
    string    本次运行结束后在故障容忍策略降级前所采取的容忍策略，取值范围同end_recover。
  status.running_records.[N].recover_records.[N].recover_start_at
    integer    **参数描述**：本次故障容忍策略开始执行时间的unix时间戳，单位为秒(s)，同时也是故障发生时间。
    **取值范围**：不涉及。
  status.running_records.[N].recover_records.[N].recover_end_at
    integer    **参数描述**：本次故障容忍策略结束时间的unix时间戳，单位为秒(s)。
    **取值范围**：不涉及。
  status.running_records.[N].recover_records.[N].recover
    string    **参数描述**：本次故障容忍策略。
    **取值范围**：枚举值如下：
    - npu_step_retry: Step重计算
    - npu_proc_restart: NPU原地热恢复
    - proc_restart: 进程原地重启
    - pod_reschedule: Pod级重调度
    - job_reschedule: Job级重调度
    - job_reschedule_with_taint: 隔离式Job重调度
  status.running_records.[N].recover_records.[N].fault_scenario
    string    **参数描述**：本次故障场景。
    **取值范围**：枚举值如下：
    - chip_fault: 芯片故障
    - node_fault: 节点故障
    - job_failed: 作业失败退出
    - job_hanged: 作业卡死
    - job_subhealth: 作业亚健康
    - error_in_log: 日志异常
  status.running_records.[N].recover_records.[N].reason
    string    **参数描述**：本次故障原因。
    **取值范围**：不涉及。
  status.running_records.[N].recover_records.[N].related_task
    string    **参数描述**：引发本次运行结束的task worker ID(如worker-0)。
    **取值范围**：不涉及。
  status.running_records.[N].recover_records.[N].recover_result
    string    **参数描述**：本次故障执行结果。
    **取值范围**：枚举值如下：
    - recovering: 执行中
    - success: 成功
    - failed: 失败
    - downgrade: 策略降级
    - terminated: 策略被终止
    - quotaExceeded: 策略执行次数超限制
  status.retention_time
    integer    **参数解释**：作业已经保留时长。
    **约束限制**：仅当创建训练作业时，设置了`reserved_time`时返回。
    **取值范围**：不涉及。
       **默认取值**：不涉及。
  status.task_ips.[N].task
    string    Task 名称，如 worker-0。
  status.task_ips.[N].ip
    string    Task IP 地址。
  status.task_ips.[N].host_ip
    string    宿主机 IP。
    **约束限制**：仅专属资源池作业返回；公共资源池作业该字段为空。
  status.task_ips.[N].schedule_count
    integer    当前 Task 的第几次调度，默认 1。
    重调度、抢占等场景下递增。
  auto_publish_config
    string    自动发布配置信息
  asset_code
    string    模型资产名
  asset_name
    string    资产名称
  asset_desc
    string    模型资产描述信息
  asset_series
    string    模型系列
  asset_version
    string    资产版本
  asset_type
    string    资产类型
  asset_source
    string    资产来源
  asset_group_id
    string    资产组id
  sub_asset_type
    string    资产子类型
  category
    string    资产类别
  api_version
    string    资产API版本
  root_asset_id
    string    根资产ID
  train_cost_time
    integer    训练任务耗时
  workspace_id
    string    任务所属工作空间名称
  user_id
    string    用户id
  user_name
    string    用户名称
  pool_type
    string    资源池类型
  pool_id
    string    资源池ID
  pool_node_count
    string    使用的资源池实例数
  flavor_id
    string    使用的资源池卡数
  priority
    integer    优先级
  training_info
    string    训练预估时长
  train_output_path
    string    **参数解释**：训练产物输出路径，如"obs://yyy/test/"。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  asset_capabilities.[N]
    array<string>    训练模型类型
  continue_task.checkpoint_id
    string    断点ID
  continue_task.source_model_id
    string    续训任务模型ID
  continue_task.source_model_name
    string    续训任务模型名称
  continue_task.epoch
    integer    轮数。
  continue_task.steps
    integer    步数。
  continue_task.is_best
    boolean    是否最优
  continue_task.skipped_steps
    integer    跳过步数，0表示不跳过。
```

## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.2755",
  "error_msg": "Job not found.",
  "error_solution": "Check whether the training job in the request is valid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
