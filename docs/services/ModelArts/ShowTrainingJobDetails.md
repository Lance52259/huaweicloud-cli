# ShowTrainingJobDetails

查询训练作业详情。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}`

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
hcloud ModelArts ShowTrainingJobDetails --cli-profile=profileName --project_id=value --training_job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    **参数解释**：训练作业类型。
    **取值范围**：
    - job：普通作业
    - federated_pool_job：资源池联邦作业
    - edge_job：边缘作业
    - hetero_job：异构作业
    - mrs_job：MRS作业
    - autosearch_job：自动化搜索作业
    - diag_job：诊断作业
    - visualization_job：可视化作业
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
  algorithm.id
    string    训练作业算法。目前支持三种形式：
      - id：只取算法的id；
      - subscription_id+item_version_id：取算法的订阅id和版本id；
      - code_dir+boot_file：取训练作业的代码目录和启动文件。
  algorithm.name
    string    算法名称。
  algorithm.subscription_id
    string    订阅算法的订阅ID。应与item_version_id一同出现。
  algorithm.item_version_id
    string    订阅算法的版本。应与subscription_id一同出现。
  algorithm.code_dir
    string    训练作业的代码目录。如：“/usr/app/”。应与boot_file一同出现，如果boot_file已经填入id或subscription_id+item_version_id，则无需填写此参数。
  algorithm.boot_file
    string    训练作业的代码启动文件，需要在代码目录下。如：“/usr/app/boot.py”。应与code_dir一同出现，如果code_dir已经填入id或subscription_id+item_version_id，则无需填写此参数。
  algorithm.autosearch_config_path
    string    自动化搜索作业的yaml配置路径，需要提供一个OBS路径。如：“obs://bucket/file.yaml”。
  algorithm.autosearch_framework_path
    string    自动化搜索作业的框架代码目录，需要提供一个OBS路径。如：“obs://bucket/files/”。
  algorithm.command
    string    自定义镜像训练作业的自定义镜像的容器的启动命令。例如python train.py。
  algorithm.parameters.[N].name
    string    参数名称。
  algorithm.parameters.[N].value
    string    参数值。
  algorithm.parameters.[N].description
    string    参数描述信息。
  algorithm.parameters.[N].constraint.type
    string    参数种类。
  algorithm.parameters.[N].constraint.editable
    boolean    是否可编辑。
  algorithm.parameters.[N].constraint.required
    boolean    是否必须。
  algorithm.parameters.[N].constraint.sensitive
    boolean    是否敏感。该功能暂未实现。
  algorithm.parameters.[N].constraint.valid_type
    string    有效种类。
  algorithm.parameters.[N].constraint.valid_range.[N]
    array<string>    有效范围。
  algorithm.parameters.[N].i18n_description.language
    string    国际语种[，可选值如下：
    - zh-cn（中文）
    - en-us（英文）](tag:hc,hk)
  algorithm.parameters.[N].i18n_description.description
    string    国际化语种的描述信息。
  algorithm.policies.auto_search.skip_search_params
    string    需要排除的超参组合。
  algorithm.policies.auto_search.reward_attrs.[N].name
    string    指标名称。
  algorithm.policies.auto_search.reward_attrs.[N].mode
    string    搜索方向。
    - max指定时表示指标值越大越好；
    - min指定时表示指标值越小越好。
  algorithm.policies.auto_search.reward_attrs.[N].regex
    string    指标正则表达式。
  algorithm.policies.auto_search.search_params.[N].name
    string    超参名称。
  algorithm.policies.auto_search.search_params.[N].param_type
    string    参数类型。
    - continuous：指定时表示这个超参是连续类型的。连续类型的超参在算法使用于训练作业时，控制台显示为输入框。
    - discrete：指定时表示这个超参是离散类型的。离散类型的超参在算法使用于训练作业时，控制台显示为下拉选择框架。
  algorithm.policies.auto_search.search_params.[N].lower_bound
    string    超参下界。
  algorithm.policies.auto_search.search_params.[N].upper_bound
    string    超参上界。
  algorithm.policies.auto_search.search_params.[N].discrete_points_num
    string    连续型超参离散化取值个数。
  algorithm.policies.auto_search.search_params.[N].discrete_values.[N]
    array<string>    离散型超参的取值列表。
  algorithm.policies.auto_search.algo_configs.[N].name
    string    搜索算法名称。
  algorithm.policies.auto_search.algo_configs.[N].params.[N].key
    string    参数键。
  algorithm.policies.auto_search.algo_configs.[N].params.[N].value
    string    参数值。
  algorithm.policies.auto_search.algo_configs.[N].params.[N].type
    string    参数种类。
  algorithm.inputs.[N].name
    string    **参数解释**：数据输入通道名称。
    **取值范围**：不涉及。
  algorithm.inputs.[N].description
    string    **参数解释**：数据输入通道描述信息。
    **取值范围**：不涉及。
  algorithm.inputs.[N].local_dir
    string    **参数解释**：数据输入通道映射的容器本地路径。例如，“/home/ma-user/modelarts/inputs/data_url_0”。
    **取值范围**：不涉及。
  algorithm.inputs.[N].access_method
    string    **参数解释**：数据输入通道路径（local_dir）的下发方式。
    **取值范围**：
    - parameter：超参形式
    - env：环境变量形式
  algorithm.inputs.[N].remote.dataset.id
    string    **参数解释**：训练作业的数据集ID。
    **取值范围**：不涉及。
  algorithm.inputs.[N].remote.dataset.version_id
    string    **参数解释**：训练作业的数据集版本ID。
    **约束限制**：使用旧版数据集即service_type不为V3时必填。
    **取值范围**：不涉及。
  algorithm.inputs.[N].remote.dataset.obs_url
    string    **参数解释**：训练作业需要的数据集OBS路径URL，ModelArts会通过数据集ID和数据集版本ID自动解析生成。如：“/usr/data/”。
    **取值范围**：不涉及。
  algorithm.inputs.[N].remote.dataset.service_type
    string    **参数解释**：数据集服务类型。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：取值为V3时表示使用的是资产服务提供的数据集，其他表示旧版数据集。
  algorithm.inputs.[N].remote.dataset.name
    string    **参数解释**：训练作业的数据集名称。
    **取值范围**：不涉及。
  algorithm.inputs.[N].remote.obs.obs_url
    string    **参数解释**：训练作业需要的数据集OBS路径URL。如：“/usr/data/”。
    **取值范围**：不涉及。
  algorithm.inputs.[N].remote_constraint.[N].data_type
    string    **参数解释**：数据输入类型，包括数据存储位置、数据集两种方式。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  algorithm.inputs.[N].remote_constraint.[N].attributes
    string    **参数解释**：相关属性。
    **约束限制**：不涉及。
    **取值范围**：
    数据输入为数据集时：
      - data_format：数据格式
      - data_segmentation：数据切分方式
      - dataset_type：标注类型
    
    **默认取值**：不涉及。
  algorithm.outputs.[N].name
    string    **参数解释**：数据输出通道名称。
    **取值范围**：不涉及。
  algorithm.outputs.[N].description
    string    **参数解释**：数据输出通道描述信息。
    **取值范围**：不涉及。
  algorithm.outputs.[N].local_dir
    string    **参数解释**：数据输出通道映射的容器本地路径。
    **取值范围**：不涉及。
  algorithm.outputs.[N].access_method
    string    **参数解释**：数据输入通道路径（local_dir）的下发方式。
    **取值范围**：
    - parameter：超参形式
    - env：环境变量形式
  algorithm.outputs.[N].remote.obs.obs_url
    string    **参数解释**：数据实际输出到OBS的路径。
    **取值范围**：不涉及。
  algorithm.engine.engine_id
    string    **参数解释**：训练作业选择的引擎规格ID。
    **取值范围**：不涉及。
  algorithm.engine.engine_name
    string    **参数解释**：训练作业选择的引擎规格名称。
    **取值范围**：不涉及。
  algorithm.engine.engine_version
    string    **参数解释**：训练作业选择的引擎规格版本。
    **取值范围**：不涉及。
  algorithm.engine.image_url
    string    **参数解释**：训练作业选择的自定义镜像地址，地址从swr服务获取。
    **取值范围**：不涉及。
  algorithm.engine.install_sys_packages
    boolean    **参数解释**：是否需要安装训练平台指定的 moxing 版本。
    **取值范围**：
    - true：需要
    - false：不需要
  algorithm.engine.image_repo_id
    string    **参数解释**：SWR企业仓实例ID，使用企业仓镜像时需传入。
    **取值范围**：不涉及。
  algorithm.local_code_dir
    string    算法的代码目录下载到训练容器内的本地路径。规则如下：
    - 必须为/home下的目录；
    - v1兼容模式下，当前字段不生效；
    - 当code_dir以file://为前缀时，当前字段不生效。
  algorithm.working_dir
    string    运行算法时所在的工作目录。规则：v1兼容模式下，当前字段不生效。
  algorithm.environments.[N].{*}
    string    -
  algorithm.summary.log_type
    string    **参数解释**：训练作业可视化日志类型，配置后训练作业可作为可视化作业数据源。
    **取值范围**：
    - tensorboard：输出TensorBoard可视化工具类型的日志
    - mindstudio-insight：输出mindstudio-insight可视化工具类型的日志
  algorithm.summary.log_dir.pfs.pfs_path
    string    **参数解释**：obs并行文件系统路径url。
    **取值范围**：不涉及。
  algorithm.summary.data_sources.[N].job.job_id
    string    **参数解释**：训练作业id。
    **取值范围**：不涉及。
  tasks.[N].role
    string    任务角色，该功能暂未支持。
  tasks.[N].algorithm.code_dir
    string    算法启动文件所在目录绝对路径。
  tasks.[N].algorithm.boot_file
    string    算法启动文件绝对路径。
  tasks.[N].algorithm.inputs.name
    string    数据输入通道名称。
  tasks.[N].algorithm.inputs.local_dir
    string    数据输入输出通道映射的容器本地路径。
  tasks.[N].algorithm.inputs.remote.obs.obs_url
    string    数据实际输出到OBS的路径。
  tasks.[N].algorithm.outputs.name
    string    数据输出通道名称。
  tasks.[N].algorithm.outputs.local_dir
    string    数据输出通道映射的容器本地路径。
  tasks.[N].algorithm.outputs.remote.obs.obs_url
    string    数据实际输出到OBS的路径。
  tasks.[N].algorithm.outputs.mode
    string    数据传输模式，默认为“upload_periodically”。
  tasks.[N].algorithm.outputs.period
    string    数据传输周期，默认为30s。
  tasks.[N].algorithm.engine.engine_id
    string    引擎规格的ID。如“caffe-1.0.0-python2.7”。
  tasks.[N].algorithm.engine.engine_name
    string    引擎规格的名称。如“Caffe”。
  tasks.[N].algorithm.engine.engine_version
    string    引擎规格的版本。对一个引擎名称，有多个版本的引擎，如使用python2.7的"Caffe-1.0.0-python2.7"等。
  tasks.[N].algorithm.engine.v1_compatible
    boolean    是否为v1兼容模式。
  tasks.[N].algorithm.engine.run_user
    string    引擎默认启动用户uid。
  tasks.[N].algorithm.engine.image_url
    string    算法选择的自定义镜像地址。
  tasks.[N].algorithm.local_code_dir
    string    算法的代码目录下载到训练容器内的本地路径。规则如下：
    - 必须为/home下的目录；
    - v1兼容模式下，当前字段不生效；
    - 当code_dir以file://为前缀时，当前字段不生效。
  tasks.[N].algorithm.working_dir
    string    运行算法时所在的工作目录。规则：v1兼容模式下，当前字段不生效。
  tasks.[N].algorithm.environments.{*}
    string    **参数解释**：训练作业相关的环境变量。
    **取值范围**：不涉及。
  tasks.[N].task_resource.pool_id
    string    **参数解释**：训练作业选择的资源池ID。
    **取值范围**：不涉及。
  tasks.[N].task_resource.flavor_id
    string    资源规格的ID。
  tasks.[N].task_resource.flavor_name
    string    资源规格的名称。
  tasks.[N].task_resource.max_num
    integer    资源规格的最大节点数。
  tasks.[N].task_resource.flavor_type
    string    资源规格的类型。可选值如下：
    - CPU
    - GPU
    - [Ascend](tag:hc,hk,fcs_super)
  tasks.[N].task_resource.billing.code
    string    **参数解释**：计费码。
    **取值范围**：不涉及。
  tasks.[N].task_resource.billing.unit_num
    integer    **参数解释**：计费单元。
    **取值范围**：不涉及。
  tasks.[N].task_resource.flavor_info.max_num
    integer    可以选择的最大节点数量（max_num，为1代表不支持分布式）。
  tasks.[N].task_resource.flavor_info.cpu.arch
    string    cpu架构。
  tasks.[N].task_resource.flavor_info.cpu.core_num
    integer    核数。
  tasks.[N].task_resource.flavor_info.gpu.unit_num
    integer    gpu卡数。
  tasks.[N].task_resource.flavor_info.gpu.product_name
    string    产品名。
  tasks.[N].task_resource.flavor_info.gpu.memory
    string    内存。
  tasks.[N].task_resource.flavor_info.npu.unit_num
    string    npu卡数。
  tasks.[N].task_resource.flavor_info.npu.product_name
    string    产品名。
  tasks.[N].task_resource.flavor_info.npu.memory
    string    内存。
  tasks.[N].task_resource.flavor_info.memory.size
    integer    内存大小。
  tasks.[N].task_resource.flavor_info.memory.unit
    string    内存单元数。
  tasks.[N].task_resource.flavor_info.disk.size
    integer    磁盘大小。
  tasks.[N].task_resource.flavor_info.disk.unit
    string    磁盘大小单位。
  tasks.[N].task_resource.attributes.{*}
    string    其他规格属性。
  tasks.[N].log_export_path.obs_url
    string    **参数解释**：训练作业日志保存OBS路径。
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
  endpoints.ssh.key_pair_names.[N]
    array<string>    SSH密钥对名称，可以在云服务器控制台（ECS）“密钥对”页面创建和查看。
  endpoints.ssh.task_urls.[N].task
    string    训练作业的任务ID。
  endpoints.ssh.task_urls.[N].url
    string    训练作业SSH连接地址。
  endpoints.jupyter_lab.url
    string    训练作业的JupyterLab地址。
  endpoints.jupyter_lab.token
    string    训练作业的JupyterLab token。
  endpoints.tensorboard.url
    string    **参数解释**：训练作业的Tensorboard地址。
    **取值范围**：不涉及。
  endpoints.tensorboard.token
    string    **参数解释**：训练作业的Tensorboard token。
    **取值范围**：不涉及。
  endpoints.mindstudio_insight.url
    string    **参数解释**：训练作业的MindStudio Insight地址。
    **取值范围**：不涉及。
  endpoints.mindstudio_insight.token
    string    **参数解释**：训练作业的MindStudio Insight token。
    **取值范围**：不涉及。
  ftjob_config.ft_job_uuid
    string    模型ID
  ftjob_config.ft_train_type
    string    模型训练类型
  ftjob_config.model_type
    string    模型类型
  ftjob_config.train_output_path
    string    训练作业输出路径
  ftjob_config.train_process
    number    训练作业进度
  ftjob_config.checkpoint_id
    string    断点ID
  ftjob_config.task_env.envs.[N].label
    string    标签
  ftjob_config.task_env.envs.[N].des
    string    描述信息
  ftjob_config.task_env.envs.[N].env_name
    string    环境变量名称
  ftjob_config.task_env.envs.[N].env_type
    string    环境变量类型
  ftjob_config.task_env.envs.[N].value
    string    环境变量值
  ftjob_config.task_env.envs.[N].modifiable
    boolean    环境变量是否可修改
  ftjob_config.task_env.envs.[N].displayable
    boolean    环境变量是否展示
  ftjob_config.task_env.envs.[N].used_steps.[N]
    array<string>    环境变量使用阶段
  ftjob_config.checkpoint_config.checkpoint_id
    string    断点ID
  ftjob_config.checkpoint_config.save_checkpoints_max
    integer    保存续训任务的步数。
    0：关闭不保，-1：自动无限制。
  ftjob_config.checkpoint_config.skipped_steps
    integer    跳过步数，0表示不跳过。
  ftjob_config.checkpoint_config.restore_training
    integer    是否续训任务。 
    0：非续训,，1:续训。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "algorithm": {
    "boot_file": "obs://test/economic_test/py_minist/minist_common.py",
    "code_dir": "obs://test/economic_test/py_minist/",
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
            "obs_url": "/test/data/py_minist/"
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
            "obs_url": "/test/train_output/"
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
    "name": "trainjob--py14_mem06-108",
    "user_name": "",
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
