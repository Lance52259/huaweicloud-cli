# CreateTrainingJob

创建训练作业。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/training-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --kind
    required    string    body    **参数解释**：训练作业类型。
    **约束限制**：不涉及。
    **取值范围**：
    - job：普通作业
    - federated_pool_job：资源池联邦作业
    - edge_job：边缘作业
    - hetero_job：异构作业
    - mrs_job：MRS作业
    - autosearch_job：自动化搜索作业
    - diag_job：诊断作业
    - visualization_job：可视化作业
    
    **默认取值**：job。
  --metadata.name
    required    string    body    训练作业名称。限制为1-64位只含数字、字母、下划线和中划线的名称。
  --algorithm.autosearch_config_path
    optional    string    body    **参数解释**：自动化搜索作业的yaml配置路径，需要提供一个OBS路径。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --algorithm.autosearch_framework_path
    optional    string    body    **参数解释**：自动化搜索作业的框架代码目录，需要提供一个OBS路径。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --algorithm.boot_file
    optional    string    body    **参数解释**：训练作业的代码启动文件，需要在代码目录下。如：“/usr/app/boot.py”。
    **约束限制**：应与code_dir一同出现，如果code_dir填入id或subscription_id+item_version_id，则此参数无需填写。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --algorithm.code_dir
    optional    string    body    **参数解释**：训练作业的代码目录。如：“/usr/app/”。
    **约束限制**：应与boot_file一同出现，如果boot_file填入id或subscription_id+item_version_id，则此参数无需填写。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --algorithm.command
    optional    string    body    **参数解释**：自定义镜像场景下，训练作业的自定义镜像的容器的启动命令。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --algorithm.engine.engine_id
    optional    string    body    训练作业选择的引擎规格ID。engine_id，engine_name+engine_version和image_url方式三选一。
  --algorithm.engine.engine_name
    optional    string    body    训练作业选择的引擎名称。如果已填写engine_id，则此参数无需填写。
  --algorithm.engine.engine_version
    optional    string    body    训练作业选择的引擎版本名称。如果已填写engine_id，则此参数无需填写。
  --algorithm.engine.image_repo_id
    optional    string    body    **参数解释**：SWR企业仓实例ID，使用企业仓镜像时需传入。
    **取值范围**：不涉及。
  --algorithm.engine.image_url
    optional    string    body    训练作业选择的自定义镜像地址，地址从swr服务获取。
  --algorithm.engine.install_sys_packages
    optional    boolean    body    是否需要安装训练平台指定的 moxing 版本。true为需要。只有填写了engine_name，engine_version，image_url参数时支持该设置。
  --algorithm.environments.{*}
    optional    string    body    **参数解释**：训练作业的环境变量。格式："key":"value"。
    **约束限制**：其中key最大允许填写8192字符，value最大允许填写4096字符，最多允许100对环境变量。变量名应该仅包含字母、数字、下划线，且以字母或下划线开头。
    注：不支持使用符号 $ 引用变量。
  --algorithm.id
    optional    string    body    **参数解释**：算法管理的算法id。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --algorithm.inputs.[N].access_method
    optional    string    body    **参数解释**：数据输入通道路径（local_dir）的下发方式。
    **约束限制**：不涉及。
    **取值范围**：
    - parameter：超参形式
    - env：环境变量形式
    
    **默认取值**：默认超参形式。
  --algorithm.inputs.[N].description
    optional    string    body    数据输入通道描述信息。
  --algorithm.inputs.[N].local_dir
    optional    string    body    数据输入通道映射的容器本地路径。例如，“/home/ma-user/modelarts/inputs/data_url_0”。
  --algorithm.inputs.[N].name
    optional    string    body    数据输入通道名称。
  --algorithm.inputs.[N].remote.dataset.dataset_proportion
    optional    integer    body    **参数解释**：精调训练作业的数据集配比比率，表示使用多少比率的该数据集进行训练。
  --algorithm.inputs.[N].remote.dataset.id
    optional    string    body    训练作业的数据集ID。
  --algorithm.inputs.[N].remote.dataset.name
    optional    string    body    **参数解释**：训练作业的数据集名称。
  --algorithm.inputs.[N].remote.dataset.obs_url
    optional    string    body    训练作业需要的数据集OBS路径URL，ModelArts会通过数据集ID和数据集版本ID自动解析生成。如：“/usr/data/”。
  --algorithm.inputs.[N].remote.dataset.service_type
    optional    string    body    **参数解释**：数据集服务类型。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：取值为V3时表示使用的是资产服务提供的数据集，其他表示旧版数据集。
  --algorithm.inputs.[N].remote.dataset.version_id
    optional    string    body    训练作业的数据集版本ID。
  --algorithm.inputs.[N].remote.obs.obs_url
    optional    string    body    训练作业需要的数据集OBS路径URL。如：“/usr/data/”。
  --algorithm.inputs.[N].remote_constraint.[N].attributes
    optional    string    body    数据输入为数据集时的相关属性。枚举值：
      - data_format 数据格式；
      - data_segmentation 数据切分方式；
      - dataset_type 标注类型。
  --algorithm.inputs.[N].remote_constraint.[N].data_type
    optional    string    body    数据输入类型，包括数据存储位置、数据集两种方式。
  --algorithm.item_version_id
    optional    string    body    **参数解释**：订阅算法的版本。
    **约束限制**：应与subscription_id一同出现。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --algorithm.local_code_dir
    optional    string    body    **参数解释**：算法的代码目录下载到训练容器内的本地路径。
    **约束限制**：
    - 必须为/home下的目录。
    - v1兼容模式下，当前字段不生效。
    - 当code_dir以file://为前缀时，当前字段不生效。
    - 不支持配置成/home/ma-user/modelarts，/home/ma-user/modelarts-dev，/home/ma-user/infer以及它们底下的目录，也不支持配置成/home/ma-user
    
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --algorithm.name
    optional    string    body    **参数解释**：算法名称。无需填写。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --algorithm.outputs.[N].access_method
    optional    string    body    **参数解释**：数据输出通道路径（local_dir）的下发方式。
    **约束限制**：不涉及。
    **取值范围**：
    - parameter：超参形式
    - env：环境变量形式
    
    **默认取值**：默认超参形式。
  --algorithm.outputs.[N].description
    optional    string    body    数据输出通道描述信息。
  --algorithm.outputs.[N].local_dir
    optional    string    body    数据输出通道映射的容器本地路径。
  --algorithm.outputs.[N].name
    optional    string    body    数据输出通道名称。
  --algorithm.outputs.[N].remote.obs.obs_url
    optional    string    body    数据实际输出到OBS的路径。
  --algorithm.parameters.[N].constraint.editable
    optional    boolean    body    是否可编辑。
  --algorithm.parameters.[N].constraint.required
    optional    boolean    body    是否必须。
  --algorithm.parameters.[N].constraint.sensitive
    optional    boolean    body    是否敏感。该功能暂未实现。
  --algorithm.parameters.[N].constraint.type
    optional    string    body    参数种类。
  --algorithm.parameters.[N].constraint.valid_range.[N]
    optional    array<string>    body    有效范围。
  --algorithm.parameters.[N].constraint.valid_type
    optional    string    body    有效种类。
  --algorithm.parameters.[N].description
    optional    string    body    参数描述信息。
  --algorithm.parameters.[N].i18n_description.description
    optional    string    body    描述信息。
  --algorithm.parameters.[N].i18n_description.language
    optional    string    body    国际语种。
  --algorithm.parameters.[N].name
    optional    string    body    参数名称。
  --algorithm.parameters.[N].value
    optional    string    body    参数值。
  --algorithm.policies.auto_search.algo_configs.[N].name
    optional    string    body    搜索算法名称。
  --algorithm.policies.auto_search.algo_configs.[N].params.[N].key
    optional    string    body    参数键。
  --algorithm.policies.auto_search.algo_configs.[N].params.[N].type
    optional    string    body    参数种类。
  --algorithm.policies.auto_search.algo_configs.[N].params.[N].value
    optional    string    body    参数值。
  --algorithm.policies.auto_search.reward_attrs.[N].mode
    optional    string    body    搜索方向。 - max指定时表示指标值越大越好； - min指定时表示指标值越小越好。
  --algorithm.policies.auto_search.reward_attrs.[N].name
    optional    string    body    指标名称。
  --algorithm.policies.auto_search.reward_attrs.[N].regex
    optional    string    body    指标正则表达式。
  --algorithm.policies.auto_search.search_params.[N].discrete_points_num
    optional    string    body    连续型超参离散化取值个数。
  --algorithm.policies.auto_search.search_params.[N].discrete_values.[N]
    optional    array<string>    body    离散型超参的取值列表。
  --algorithm.policies.auto_search.search_params.[N].lower_bound
    optional    string    body    超参下界。
  --algorithm.policies.auto_search.search_params.[N].name
    optional    string    body    超参名称。
  --algorithm.policies.auto_search.search_params.[N].param_type
    optional    string    body    参数类型。 - continuous：指定时表示这个超参是连续类型的。连续类型的超参在算法使用于训练作业时，控制台显示为输入框。 - discrete：指定时表示这个超参是离散类型的。离散类型的超参在算法使用于训练作业时，控制台显示为下拉选择框架。
  --algorithm.policies.auto_search.search_params.[N].upper_bound
    optional    string    body    超参上界。
  --algorithm.policies.auto_search.skip_search_params
    optional    string    body    需要排除的超参组合。
  --algorithm.subscription_id
    optional    string    body    **参数解释**：订阅算法的订阅ID。
    **约束限制**：应与item_version_id一同出现。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --algorithm.summary.data_sources.[N].job.job_id
    optional    string    body    **参数解释**：训练作业id。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --algorithm.summary.data_sources.[N].nfs.nfs_path
    optional    string    body    **参数解释**：sfsTurbo弹性文件系统url，如“140f956f-c31-*****.150f886f-c37-*****.sfsturbo.internal:/”。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --algorithm.summary.log_dir.pfs.pfs_path
    optional    string    body    **参数解释**：obs并行文件系统路径url。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --algorithm.summary.log_type
    optional    string    body    **参数解释**：训练作业可视化日志类型，配置后训练作业可作为可视化作业数据源。
    **约束限制**：不涉及。
    **取值范围**：
    - tensorboard：输出TensorBoard可视化工具类型的日志
    - mindstudio-insight：输出mindstudio-insight可视化工具类型的日志
    
    **默认取值**：不涉及。
  --algorithm.working_dir
    optional    string    body    **参数解释**：运行算法时所在的工作目录。
    **约束限制**：v1兼容模式下，当前字段不生效。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --endpoints.ssh.key_pair_names.[N]
    optional    array<string>    body    SSH密钥对名称，可以在云服务器控制台（ECS）“密钥对”页面创建和查看。
  --ftjob_config.checkpoint_config.checkpoint_id
    optional    string    body    断点ID
  --ftjob_config.checkpoint_config.restore_training
    optional    integer    body    是否续训任务。 
    0：非续训,，1:续训。
  --ftjob_config.checkpoint_config.save_checkpoints_max
    optional    integer    body    保存续训任务的步数。
    0：关闭不保，-1：自动无限制。
  --ftjob_config.checkpoint_config.skipped_steps
    optional    integer    body    跳过步数，0表示不跳过。
  --ftjob_config.checkpoint_id
    optional    string    body    断点ID
  --ftjob_config.ft_job_uuid
    optional    string    body    模型ID
  --ftjob_config.ft_train_type
    optional    string    body    模型训练类型
  --ftjob_config.model_type
    optional    string    body    模型类型
  --ftjob_config.task_env.envs.[N].des
    optional    string    body    描述信息
  --ftjob_config.task_env.envs.[N].displayable
    optional    boolean    body    环境变量是否展示
  --ftjob_config.task_env.envs.[N].env_name
    optional    string    body    环境变量名称
  --ftjob_config.task_env.envs.[N].env_type
    optional    string    body    环境变量类型
  --ftjob_config.task_env.envs.[N].label
    optional    string    body    标签
  --ftjob_config.task_env.envs.[N].modifiable
    optional    boolean    body    环境变量是否可修改
  --ftjob_config.task_env.envs.[N].used_steps.[N]
    optional    array<string>    body    环境变量使用阶段
  --ftjob_config.task_env.envs.[N].value
    optional    string    body    环境变量值
  --ftjob_config.train_output_path
    optional    string    body    训练作业输出路径
  --ftjob_config.train_process
    optional    number    body    训练作业进度
  --metadata.annotations.{*}
    optional    string    body    **参数解释**：训练作业高级功能配置。可选取值如下：
      - "job_template": "Template RL"（异构作业）
      - "fault-tolerance/job-retry-num": "3"（故障自动重启次数）
      - "fault-tolerance/job-unconditional-retry": "true"（无条件重启）
      - "fault-tolerance/hang-retry": "true"（卡死重启）
      - "jupyter-lab/enable": "true"（JupyterLab训练应用程序）
      - "tensorboard/enable": "true"（TensorBoard训练应用程序）
      - "mindstudio-insight/enable": "true"（MindStudio Insight训练应用程序）
      - "fault-tolerance/hccl_op_retry":"true"（算子重执行）
      - "performance_diagnosis_enabled":"true"（性能诊断功能）
      - "record/code-dir": "obs dir"（代码备份功能）
      - "fault-tolerance/pod-retry-num": "3"（Pod级故障自动重启次数）
    **约束限制**：不涉及。
  --metadata.description
    optional    string    body    对训练作业的描述，默认为“NULL”，字符串的长度限制为[0, 256]。
  --metadata.training_experiment_reference.description
    optional    string    body    **参数解释**：描述信息。
    **约束限制**：最大长度256，不支持特殊字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --metadata.training_experiment_reference.id
    optional    string    body    **参数解释**：实验ID，填写实验ID时，此训练作业将会纳入该已有实验分组，填写前请确保该实验ID真实存在。
    **取值范围**：不涉及。
  --metadata.training_experiment_reference.name
    optional    string    body    **参数解释**：实验名称，只填写实验名称时，将会创建该实验分组，并将此训练作业纳入该分组。
    **约束限制**：最大长度64，不支持特殊字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --metadata.workspace_id
    optional    string    body    指定作业所处的工作空间，默认值为“0”。
  --spec.asset_id
    optional    string    body    **参数解释**：精调训练作业资产模型ID。
  --spec.asset_model.code
    optional    string    body    **参数解释**：模型名称。
    **取值范围**：不涉及。
  --spec.asset_model.desc
    optional    string    body    **参数解释**：模型描述。
    **取值范围**：不涉及。
  --spec.asset_model.model_desc
    optional    string    body    **参数解释**：模型资产描述。\n**取值范围**：不涉及。
  --spec.asset_model.name
    optional    string    body    **参数解释**：模型名称。
    **取值范围**：不涉及。
  --spec.asset_model.parent_asset_id
    optional    string    body    **参数解释**：父资产ID（可选），选择已有模型时传递。\n**取值范围**：不涉及。
  --spec.asset_model.series
    optional    string    body    **参数解释**：模型品牌。
    **取值范围**：不涉及。
  --spec.asset_model.type
    optional    string    body    **参数解释**：模型类型。
    **取值范围**：不涉及。
  --spec.asset_model.version
    optional    string    body    **参数解释**：模型发布版本。
    **取值范围**：不涉及。
  --spec.auto_stop.duration
    optional    integer    body    运行时长，最小值为1。
  --spec.auto_stop.time_unit
    optional    string    body    时间单位。可选取值如下：
    - HOURS
  --spec.custom_metrics.[N].exec.command.[N]
    optional    array<string>    body    **参数解释**： 命令行方式采集指标。
    **取值范围**： 不涉及。
  --spec.custom_metrics.[N].http_get.path
    optional    string    body    **参数解释**： http获取指标的url路径，与下面的端口必须同时填或者不填。
    **取值范围**： 不涉及。
  --spec.custom_metrics.[N].http_get.port
    optional    integer    body    **参数解释**： http获取指标的端口，与上面的url路径必须同时填或者不填。
    **取值范围**： 不涉及。
  --spec.log_export_config.rotation_enabled
    optional    boolean    body    **参数解释**：是否开启日志分时段下载。
    **约束限制**：不涉及。
    **取值范围**：
    - true：开启日志分时段下载
    - false：关闭日志分时段下载
    **默认取值**：false。
  --spec.log_export_config.version
    optional    string    body    **参数解释**：日志版本号。
    **约束限制**：
    - 日志版本取值为v0、v1，默认为v0。
    **取值范围**：v0、v1
    **默认取值**：v0。
  --spec.log_export_path.host_path
    optional    string    body    训练作业日志保存的宿主机的路径，如：“/example/path”。
  --spec.log_export_path.obs_url
    optional    string    body    训练作业日志保存的OBS地址，如：“obs://example/path”。
  --spec.notification.events.[N]
    optional    array<string>    body    **参数解释**：触发消息通知的训练事件。
    **约束限制**：枚举值：
    - JobStarted：作业开始
    - JobCompleted：作业结束
    - JobFailed：作业失败
    - JobTerminated：作业终止
    - JobRestarted：作业重启
    - JobHanged：作业卡死
    - JobPreempted：作业抢占
  --spec.notification.topic_urn
    optional    string    body    **参数解释**：消息通知服务中所选主题的URN唯一资源标识。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.output_model.obs.local_path
    optional    string    body    **参数解释**：自定义训练作业产物保存的宿主机的路径，如：“/example/path”。
    **取值范围**：不涉及。
  --spec.output_model.obs.obs_path
    optional    string    body    **参数解释**：自定义训练作业产物保存的OBS地址，如：“obs://example/path”。
    **取值范围**：不涉及。
  --spec.reserved_time.duration
    optional    integer    body    **参数解释**：保留时长。
    **约束限制**：不涉及。
    **取值范围**：最小值为1。
    **默认取值**：不涉及。
  --spec.reserved_time.time_unit
    optional    string    body    **参数解释**：时间单位。
    **约束限制**：不涉及。
    **取值范围**：
    - HOURS：小时
    
    **默认取值**：不涉及。
  --spec.resource.flavor_id
    optional    string    body    **参数解释**：训练作业资源规格id。
    **约束限制**：不涉及。
    **取值范围**：CPU规格专属资源池不支持指定flavor_id。GPU/Ascend规格专属资源池可选取值如下：
    - modelarts.pool.visual.xlarge（1卡）
    - modelarts.pool.visual.2xlarge（2卡）
    - modelarts.pool.visual.4xlarge（4卡）
    - modelarts.pool.visual.8xlarge（8卡）
    - modelarts.pool.visual.16xlarge（16卡，当前仅限Snt9b23超节点资源池）
    
    **默认取值**：不涉及。
  --spec.resource.main_container_customized_flavor.accelerator_num
    optional    number    body    **参数解释**：加速卡卡数。
    **取值范围**：大于等于零。
  --spec.resource.main_container_customized_flavor.cpu_core_num
    optional    number    body    **参数解释**：cpu核数。
    **取值范围**：大于零。
  --spec.resource.main_container_customized_flavor.mem_size
    optional    number    body    **参数解释**：内存大小。
    **取值范围**：大于零。
  --spec.resource.node_count
    optional    integer    body    **参数解释**：资源池创建训练作业使用节点数。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：默认单节点。
  --spec.resource.pool_group_id
    optional    string    body    **参数解释**：资源池联邦id。
    **约束限制**：当kind为federated_pool_job时，该字段必填。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.resource.pool_id
    optional    string    body    **参数解释**：专属资源池id。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.retention.policy
    optional    string    body    **参数解释**：作业级库记录自动老化策略。
    **约束限制**：
      - 仅当平台开启作业老化能力且作业类型为自定义训练作业（kind=job）时生效；
      - 与用户级「作业自动老化」开关联动：
        - 用户级开关**开启**：该用户下所有作业均参与老化（`policy=disabled` 不能单独豁免）；
        - 用户级开关**关闭**：仅 `policy=enabled` 的作业参与老化；未设置或 `disabled` 均不参与。
    **取值范围**：
      - enabled：开启本作业老化
      - disabled：关闭本作业老化（仅在用户级开关关闭时有效）
    **默认取值**：不传表示未单独设置，跟随用户级开关策略。
  --spec.schedule_policy.preemptible
    optional    boolean    body    **参数解释**：是否可以被抢占。
    **约束限制**：不涉及。
    **取值范围**：
    - true：可以被抢占
    - false：不可以被抢占
    
    **默认取值**：不涉及。
  --spec.schedule_policy.preferred_affinity.node_affinity.[N].preference.matchExpressions.[N].key
    optional    string    body    **参数解释**：选择器应用的标签键。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.schedule_policy.preferred_affinity.node_affinity.[N].preference.matchExpressions.[N].operator
    optional    string    body    **参数解释**：表示键与一组值之间的关系。 
    **约束限制**：有效的运算符包括 In、NotIn、Exists、DoesNotExist、Gt 和 Lt。
    **取值范围**：
    - In：表示键的值必须在给定的值列表中。例如，如果键是 color，值列表是 ["red", "blue"]，那么 color In ["red", "blue"] 表示 color 的值必须是 red 或 blue。
    - NotIn：表示键的值不能在给定的值列表中。例如，color NotIn ["red", "blue"] 表示 color 的值不能是 red 或 blue。
    - Exists：表示键必须存在，但对其值没有特定要求。例如，color Exists 表示必须存在 color 这个键，无论其值是什么。
    - DoesNotExist：表示键不能存在。例如，color DoesNotExist 表示不能存在 color 这个键。
    - Gt：表示键的值必须大于给定的值。例如，如果键是 age，age Gt 18 表示 age 的值必须大于 18。
    - Lt：表示键的值必须小于给定的值。例如，age Lt 18 表示 age 的值必须小于 18。
    **默认取值**：不涉及。
  --spec.schedule_policy.preferred_affinity.node_affinity.[N].preference.matchExpressions.[N].values.[N]
    optional    array<string>    body    **参数解释**：一个字符串值数组。
    **约束限制**：如果操作符是“In”或“NotIn”，则该值数组不能为空。如果操作符是“Exists”或“DoesNotExist”，则该值数组必须为空。如果操作符是“Gt”或“Lt”，则该值数组必须包含一个元素，该元素将被解释为整数。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.schedule_policy.preferred_affinity.node_affinity.[N].preference.matchFields.[N].key
    optional    string    body    **参数解释**：选择器应用的标签键。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.schedule_policy.preferred_affinity.node_affinity.[N].preference.matchFields.[N].operator
    optional    string    body    **参数解释**：表示键与一组值之间的关系。 
    **约束限制**：有效的运算符包括 In、NotIn、Exists、DoesNotExist、Gt 和 Lt。
    **取值范围**：
    - In：表示键的值必须在给定的值列表中。例如，如果键是 color，值列表是 ["red", "blue"]，那么 color In ["red", "blue"] 表示 color 的值必须是 red 或 blue。
    - NotIn：表示键的值不能在给定的值列表中。例如，color NotIn ["red", "blue"] 表示 color 的值不能是 red 或 blue。
    - Exists：表示键必须存在，但对其值没有特定要求。例如，color Exists 表示必须存在 color 这个键，无论其值是什么。
    - DoesNotExist：表示键不能存在。例如，color DoesNotExist 表示不能存在 color 这个键。
    - Gt：表示键的值必须大于给定的值。例如，如果键是 age，age Gt 18 表示 age 的值必须大于 18。
    - Lt：表示键的值必须小于给定的值。例如，age Lt 18 表示 age 的值必须小于 18。
    **默认取值**：不涉及。
  --spec.schedule_policy.preferred_affinity.node_affinity.[N].preference.matchFields.[N].values.[N]
    optional    array<string>    body    **参数解释**：一个字符串值数组。
    **约束限制**：如果操作符是“In”或“NotIn”，则该值数组不能为空。如果操作符是“Exists”或“DoesNotExist”，则该值数组必须为空。如果操作符是“Gt”或“Lt”，则该值数组必须包含一个元素，该元素将被解释为整数。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.schedule_policy.preferred_affinity.node_affinity.[N].weight
    optional    integer    body    **参数解释**：与匹配相应 nodeSelectorTerm 相关的权重
    **约束限制**：不涉及。
    **取值范围**：范围为 1-100。
    **默认取值**：不涉及。
  --spec.schedule_policy.priority
    optional    integer    body    **参数解释**：训练作业优先级。
    **约束限制**：
    - 仅使用专属资源池训练时才支持设置训练作业优先级。
    - 作业优先级取值为1~3，默认优先级为1，最高优先级为3。
    默认用户权限可选择优先级1和2，配置了“设置作业为高优先级权限”的用户可选择优先级1~3。
    
    **取值范围**：0-3
    **默认取值**：不涉及。
  --spec.schedule_policy.required_affinity.affinity_group_level
    optional    string    body    **参数解释**：亲和组的网络拓扑约束。
    **约束限制**：affinity_type为networkTopology时有效，系统会将affinity_group_size个task组成的亲和组调度至不高于affinity_group_level层的节点组中。
    用户向超节点资源池投递训练作业，如果未设置亲和组的网络拓扑约束，系统会默认赋值为hyperinstanceGroup。
    **取值范围**：
    - hyperinstance：超节点级
    - slice: 柜级
    
    **默认取值**：默认值hyperinstanceGroup。
  --spec.schedule_policy.required_affinity.affinity_group_size
    optional    integer    body    **参数解释**：亲和组大小。
    **约束限制**：affinity_type为hyperinstance或networkTopology时必填，系统会将affinity_group_size个task调度到一个超节点内组成亲和组。affinity_group_size的大小不能超过超节点的步长。
    用户向超节点资源池投递训练作业，如果未设置亲和组大小，系统会默认赋值为1。
    **取值范围**：不涉及。
    **默认取值**：默认值1。
  --spec.schedule_policy.required_affinity.affinity_type
    optional    string    body    **参数解释**：亲和调度策略。
    **约束限制**：不涉及。
    **取值范围**：
    - cabinet：强整柜调度
    - hyperinstance：超节点亲和调度
    - networkTopology: 网络拓扑亲和调度
    
    **默认取值**：不涉及。
  --spec.schedule_policy.required_affinity.job_level
    optional    string    body    **参数解释**：作业整体的网络拓扑约束。
    **约束限制**：affinity_type为networkTopology时有效，系统会将作业的所有task调度至不高于job_level层的节点组中。
    用户向超节点资源池投递训练作业，如果未设置作业整体的网络拓扑约束，系统会默认赋值为cluster。
    **取值范围**：
    - cluster：资源池级
    - hyperinstanceGroup: 超节点级
    
    **默认取值**：默认值cluster。
  --spec.schedule_policy.required_affinity.node_affinity.nodeSelectorTerms.[N].matchExpressions.[N].key
    optional    string    body    **参数解释**：选择器应用的标签键。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.schedule_policy.required_affinity.node_affinity.nodeSelectorTerms.[N].matchExpressions.[N].operator
    optional    string    body    **参数解释**：表示键与一组值之间的关系。 
    **约束限制**：有效的运算符包括 In、NotIn、Exists、DoesNotExist、Gt 和 Lt。
    **取值范围**：
    - In：表示键的值必须在给定的值列表中。例如，如果键是 color，值列表是 ["red", "blue"]，那么 color In ["red", "blue"] 表示 color 的值必须是 red 或 blue。
    - NotIn：表示键的值不能在给定的值列表中。例如，color NotIn ["red", "blue"] 表示 color 的值不能是 red 或 blue。
    - Exists：表示键必须存在，但对其值没有特定要求。例如，color Exists 表示必须存在 color 这个键，无论其值是什么。
    - DoesNotExist：表示键不能存在。例如，color DoesNotExist 表示不能存在 color 这个键。
    - Gt：表示键的值必须大于给定的值。例如，如果键是 age，age Gt 18 表示 age 的值必须大于 18。
    - Lt：表示键的值必须小于给定的值。例如，age Lt 18 表示 age 的值必须小于 18。
    **默认取值**：不涉及。
  --spec.schedule_policy.required_affinity.node_affinity.nodeSelectorTerms.[N].matchExpressions.[N].values.[N]
    optional    array<string>    body    **参数解释**：一个字符串值数组。
    **约束限制**：如果操作符是“In”或“NotIn”，则该值数组不能为空。如果操作符是“Exists”或“DoesNotExist”，则该值数组必须为空。如果操作符是“Gt”或“Lt”，则该值数组必须包含一个元素，该元素将被解释为整数。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.schedule_policy.required_affinity.node_affinity.nodeSelectorTerms.[N].matchFields.[N].key
    optional    string    body    **参数解释**：选择器应用的标签键。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.schedule_policy.required_affinity.node_affinity.nodeSelectorTerms.[N].matchFields.[N].operator
    optional    string    body    **参数解释**：表示键与一组值之间的关系。 
    **约束限制**：有效的运算符包括 In、NotIn、Exists、DoesNotExist、Gt 和 Lt。
    **取值范围**：
    - In：表示键的值必须在给定的值列表中。例如，如果键是 color，值列表是 ["red", "blue"]，那么 color In ["red", "blue"] 表示 color 的值必须是 red 或 blue。
    - NotIn：表示键的值不能在给定的值列表中。例如，color NotIn ["red", "blue"] 表示 color 的值不能是 red 或 blue。
    - Exists：表示键必须存在，但对其值没有特定要求。例如，color Exists 表示必须存在 color 这个键，无论其值是什么。
    - DoesNotExist：表示键不能存在。例如，color DoesNotExist 表示不能存在 color 这个键。
    - Gt：表示键的值必须大于给定的值。例如，如果键是 age，age Gt 18 表示 age 的值必须大于 18。
    - Lt：表示键的值必须小于给定的值。例如，age Lt 18 表示 age 的值必须小于 18。
    **默认取值**：不涉及。
  --spec.schedule_policy.required_affinity.node_affinity.nodeSelectorTerms.[N].matchFields.[N].values.[N]
    optional    array<string>    body    **参数解释**：一个字符串值数组。
    **约束限制**：如果操作符是“In”或“NotIn”，则该值数组不能为空。如果操作符是“Exists”或“DoesNotExist”，则该值数组必须为空。如果操作符是“Gt”或“Lt”，则该值数组必须包含一个元素，该元素将被解释为整数。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.volumes.[N].nfs.local_path
    optional    string    body    挂载到训练容器中的路径，如：“/example/path”。
  --spec.volumes.[N].nfs.nfs_server_path
    optional    string    body    nfs服务端路径，如：“10.10.10.10:/example/path”。
  --spec.volumes.[N].nfs.read_only
    optional    boolean    body    nfs挂载卷在容器中是否只读。
  --spec.volumes.[N].obs.local_path
    optional    string    body    **参数解释**：挂载到训练容器中的路径，如：“/example/path”。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.volumes.[N].obs.obs_path
    optional    string    body    **参数解释**：需要挂载的obs路径。如：“/test-bucket/path”。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.volumes.[N].pfs.local_path
    optional    string    body    挂载到训练容器中的路径，如：“/example/path”。
  --spec.volumes.[N].pfs.pfs_path
    optional    string    body    obsfs的地址。如：“/test-bucket/path”。
  --tasks.[N].algorithm.boot_file
    optional    string    body    **参数解释**：算法的代码启动文件，需要在代码目录下。如：“/usr/app/boot.py”。
    **约束限制**：应与code_dir一同出现。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.code_dir
    optional    string    body    **参数解释**：算法的代码目录。如：“/usr/app/”。
    **约束限制**：应与boot_file一同出现。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.engine.engine_id
    optional    string    body    **参数解释**：异构作业引擎规格的ID。如“caffe-1.0.0-python2.7”。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.engine.engine_name
    optional    string    body    **参数解释**：异构作业引擎规格的名称。如“Caffe”。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.engine.engine_version
    optional    string    body    **参数解释**：异构作业引擎规格的版本。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.engine.image_url
    optional    string    body    **参数解释**：算法选择的自定义镜像地址。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.engine.run_user
    optional    string    body    **参数解释**：容器镜像启动用户，默认为1000，仅自定义镜像场景下支持配置。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.environments.{*}
    optional    string    body    **参数解释**：训练作业环境变量。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.inputs.[N].description
    optional    string    body    **参数解释**：数据输入通道描述信息。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.inputs.[N].local_dir
    optional    string    body    **参数解释**：数据输入通道映射的容器本地路径。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.inputs.[N].name
    optional    string    body    **参数解释**：数据输入通道名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.inputs.[N].remote.dataset.dataset_proportion
    optional    integer    body    **参数解释**：精调训练作业的数据集配比比率，表示使用多少比率的该数据集进行训练。
  --tasks.[N].algorithm.inputs.[N].remote.dataset.id
    optional    string    body    训练作业的数据集ID。
  --tasks.[N].algorithm.inputs.[N].remote.dataset.name
    optional    string    body    **参数解释**：训练作业的数据集名称。
  --tasks.[N].algorithm.inputs.[N].remote.dataset.obs_url
    optional    string    body    训练作业需要的数据集OBS路径URL，ModelArts会通过数据集ID和数据集版本ID自动解析生成。如：“/usr/data/”。
  --tasks.[N].algorithm.inputs.[N].remote.dataset.service_type
    optional    string    body    **参数解释**：数据集服务类型。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：取值为V3时表示使用的是资产服务提供的数据集，其他表示旧版数据集。
  --tasks.[N].algorithm.inputs.[N].remote.dataset.version_id
    optional    string    body    训练作业的数据集版本ID。
  --tasks.[N].algorithm.inputs.[N].remote.obs.obs_url
    optional    string    body    训练作业需要的数据集OBS路径URL。如：“/usr/data/”。
  --tasks.[N].algorithm.job_config.engine.engine_id
    optional    string    body    **参数解释**：算法选择的引擎规格ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.job_config.engine.engine_name
    optional    string    body    **参数解释**：算法选择的引擎规格名称。
    **约束限制**：若填入engine_id则无需填写。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.job_config.engine.engine_version
    optional    string    body    **参数解释**：算法选择的引擎规格版本。
    **约束限制**：若填入engine_id则无需填写。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.job_config.engine.image_url
    optional    string    body    **参数解释**：算法选择的自定义镜像地址。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.job_config.engine.run_user
    optional    string    body    **参数解释**：容器镜像启动用户，默认为1000，仅自定义镜像场景下支持配置。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.job_config.inputs.[N].access_method
    optional    string    body    **参数解释**：数据输入通道路径（local_dir）的下发方式。
    **约束限制**：不涉及。
    **取值范围**：
    - parameter：超参形式
    - env：环境变量形式
    
    **默认取值**：默认超参形式。
  --tasks.[N].algorithm.job_config.inputs.[N].description
    optional    string    body    数据输入通道描述信息。
  --tasks.[N].algorithm.job_config.inputs.[N].local_dir
    optional    string    body    数据输入通道映射的容器本地路径。例如，“/home/ma-user/modelarts/inputs/data_url_0”。
  --tasks.[N].algorithm.job_config.inputs.[N].name
    optional    string    body    数据输入通道名称。
  --tasks.[N].algorithm.job_config.inputs.[N].remote.dataset.dataset_proportion
    optional    integer    body    **参数解释**：精调训练作业的数据集配比比率，表示使用多少比率的该数据集进行训练。
  --tasks.[N].algorithm.job_config.inputs.[N].remote.dataset.id
    optional    string    body    训练作业的数据集ID。
  --tasks.[N].algorithm.job_config.inputs.[N].remote.dataset.name
    optional    string    body    **参数解释**：训练作业的数据集名称。
  --tasks.[N].algorithm.job_config.inputs.[N].remote.dataset.obs_url
    optional    string    body    训练作业需要的数据集OBS路径URL，ModelArts会通过数据集ID和数据集版本ID自动解析生成。如：“/usr/data/”。
  --tasks.[N].algorithm.job_config.inputs.[N].remote.dataset.service_type
    optional    string    body    **参数解释**：数据集服务类型。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：取值为V3时表示使用的是资产服务提供的数据集，其他表示旧版数据集。
  --tasks.[N].algorithm.job_config.inputs.[N].remote.dataset.version_id
    optional    string    body    训练作业的数据集版本ID。
  --tasks.[N].algorithm.job_config.inputs.[N].remote.obs.obs_url
    optional    string    body    训练作业需要的数据集OBS路径URL。如：“/usr/data/”。
  --tasks.[N].algorithm.job_config.inputs.[N].remote_constraint.[N].attributes
    optional    string    body    数据输入为数据集时的相关属性。枚举值：
      - data_format 数据格式；
      - data_segmentation 数据切分方式；
      - dataset_type 标注类型。
  --tasks.[N].algorithm.job_config.inputs.[N].remote_constraint.[N].data_type
    optional    string    body    数据输入类型，包括数据存储位置、数据集两种方式。
  --tasks.[N].algorithm.job_config.outputs.[N].access_method
    optional    string    body    **参数解释**：数据输出通道路径（local_dir）的下发方式。
    **约束限制**：不涉及。
    **取值范围**：
    - parameter：超参形式
    - env：环境变量形式
    
    **默认取值**：默认超参形式。
  --tasks.[N].algorithm.job_config.outputs.[N].description
    optional    string    body    数据输出通道描述信息。
  --tasks.[N].algorithm.job_config.outputs.[N].local_dir
    optional    string    body    数据输出通道映射的容器本地路径。
  --tasks.[N].algorithm.job_config.outputs.[N].name
    optional    string    body    数据输出通道名称。
  --tasks.[N].algorithm.job_config.outputs.[N].remote.obs.obs_url
    optional    string    body    数据实际输出到OBS的路径。
  --tasks.[N].algorithm.job_config.parameters.[N].constraint.editable
    optional    boolean    body    是否可编辑。
  --tasks.[N].algorithm.job_config.parameters.[N].constraint.required
    optional    boolean    body    是否必须。
  --tasks.[N].algorithm.job_config.parameters.[N].constraint.sensitive
    optional    boolean    body    是否敏感。该功能暂未实现。
  --tasks.[N].algorithm.job_config.parameters.[N].constraint.type
    optional    string    body    参数种类。
  --tasks.[N].algorithm.job_config.parameters.[N].constraint.valid_range.[N]
    optional    array<string>    body    有效范围。
  --tasks.[N].algorithm.job_config.parameters.[N].constraint.valid_type
    optional    string    body    有效种类。
  --tasks.[N].algorithm.job_config.parameters.[N].description
    optional    string    body    参数描述信息。
  --tasks.[N].algorithm.job_config.parameters.[N].i18n_description.description
    optional    string    body    国际化语种的描述信息。
  --tasks.[N].algorithm.job_config.parameters.[N].i18n_description.language
    optional    string    body    国际语种[，可选值如下：
    - zh-cn（中文）
    - en-us（英文）](tag:hc,hk)
  --tasks.[N].algorithm.job_config.parameters.[N].name
    optional    string    body    参数名称。
  --tasks.[N].algorithm.job_config.parameters.[N].value
    optional    string    body    参数值。
  --tasks.[N].algorithm.local_code_dir
    optional    string    body    **参数解释**：算法的代码目录下载到训练容器内的本地路径。
    **约束限制**：
    - 必须为/home下的目录；
    - v1兼容模式下，当前字段不生效；
    - 当code_dir以file://为前缀时，当前字段不生效。
    
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.outputs.[N].description
    optional    string    body    **参数解释**：数据输出通道描述信息。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.outputs.[N].local_dir
    optional    string    body    **参数解释**：数据输出通道映射的容器本地路径。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.outputs.[N].name
    optional    string    body    **参数解释**：数据输出通道名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.outputs.[N].remote.obs.obs_url
    optional    string    body    **参数解释**：数据实际输出到OBS的路径。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].algorithm.working_dir
    optional    string    body    **参数解释**：运行算法时所在的工作目录。
    **约束限制**：v1兼容模式下，当前字段不生效。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].log_export_path.obs_url
    optional    string    body    **参数解释**：训练作业日志保存OBS路径。
    **约束限制**：不涉及。
  --tasks.[N].role
    optional    string    body    **参数解释**：任务角色，该功能暂未支持。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].task_resource.flavor_id
    optional    string    body    **参数解释**：训练作业选择的资源规格ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].task_resource.node_count
    optional    integer    body    **参数解释**：训练作业选择的资源副本数。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tasks.[N].task_resource.pool_id
    optional    string    body    **参数解释**：训练任务选择的资源池ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --train_type
    optional    string    body    **参数解释**：类型。
    **约束限制**：不涉及。
    **取值范围**：SFT（全量微调）、PRETRAIN（预训练）、LORA（lora微调）、DPO（dpo强化学习）、RFT（rft强化学习）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateTrainingJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateTrainingJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "algorithm": {
      "autosearch_config_path": "string",
      "autosearch_framework_path": "string",
      "boot_file": "string",
      "code_dir": "string",
      "command": "string",
      "engine": {
        "engine_id": "string",
        "engine_name": "string",
        "engine_version": "string",
        "image_repo_id": "string",
        "image_url": "string",
        "install_sys_packages": true
      },
      "environments": {
        "{*}": "value"
      },
      "id": "string",
      "inputs": [
        {
          "access_method": "string",
          "description": "string",
          "local_dir": "string",
          "name": "string",
          "remote": {
            "dataset": {
              "dataset_proportion": 0,
              "id": "string",
              "name": "string",
              "obs_url": "string",
              "service_type": "string",
              "version_id": "string"
            },
            "obs": {
              "obs_url": "string"
            }
          },
          "remote_constraint": [
            {
              "attributes": "string",
              "data_type": "string"
            }
          ]
        }
      ],
      "item_version_id": "string",
      "local_code_dir": "string",
      "name": "string",
      "outputs": [
        {
          "access_method": "string",
          "description": "string",
          "local_dir": "string",
          "name": "string",
          "remote": {
            "obs": {
              "obs_url": "string"
            }
          }
        }
      ],
      "parameters": [
        {
          "constraint": {
            "editable": true,
            "required": true,
            "sensitive": true,
            "type": "string",
            "valid_range": [
              {}
            ],
            "valid_type": "string"
          },
          "description": "string",
          "i18n_description": {
            "description": "string",
            "language": "string"
          },
          "name": "string",
          "value": "string"
        }
      ],
      "policies": {
        "auto_search": {
          "algo_configs": [
            {
              "name": "string",
              "params": [
                {
                  "key": "string",
                  "type": "string",
                  "value": "string"
                }
              ]
            }
          ],
          "reward_attrs": [
            {
              "mode": "string",
              "name": "string",
              "regex": "string"
            }
          ],
          "search_params": [
            {
              "discrete_points_num": "string",
              "discrete_values": [
                {}
              ],
              "lower_bound": "string",
              "name": "string",
              "param_type": "string",
              "upper_bound": "string"
            }
          ],
          "skip_search_params": "string"
        }
      },
      "subscription_id": "string",
      "summary": {
        "data_sources": [
          {
            "job": {
              "job_id": "string"
            },
            "nfs": {
              "nfs_path": "string"
            }
          }
        ],
        "log_dir": {
          "pfs": {
            "pfs_path": "string"
          }
        },
        "log_type": "string"
      },
      "working_dir": "string"
    },
    "endpoints": {
      "ssh": {
        "key_pair_names": [
          {}
        ]
      }
    },
    "ftjob_config": {
      "checkpoint_config": {
        "checkpoint_id": "string",
        "restore_training": 0,
        "save_checkpoints_max": 0,
        "skipped_steps": 0
      },
      "checkpoint_id": "string",
      "ft_job_uuid": "string",
      "ft_train_type": "string",
      "model_type": "string",
      "task_env": {
        "envs": [
          {
            "des": "string",
            "displayable": true,
            "env_name": "string",
            "env_type": "string",
            "label": "string",
            "modifiable": true,
            "used_steps": [
              {}
            ],
            "value": "string"
          }
        ]
      },
      "train_output_path": "string",
      "train_process": 0
    },
    "kind": "string",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "description": "string",
      "name": "string",
      "training_experiment_reference": {
        "description": "string",
        "id": "string",
        "name": "string"
      },
      "workspace_id": "string"
    },
    "spec": {
      "asset_id": "string",
      "asset_model": {
        "code": "string",
        "desc": "string",
        "model_desc": "",
        "name": "string",
        "parent_asset_id": "",
        "series": "string",
        "type": "string",
        "version": "string"
      },
      "auto_stop": {
        "duration": 0,
        "time_unit": "string"
      },
      "custom_metrics": [
        {
          "exec": {
            "command": [
              {}
            ]
          },
          "http_get": {
            "path": "/raw",
            "port": 0
          }
        }
      ],
      "log_export_config": {
        "rotation_enabled": true,
        "version": "string"
      },
      "log_export_path": {
        "host_path": "string",
        "obs_url": "string"
      },
      "notification": {
        "events": [
          {}
        ],
        "topic_urn": "string"
      },
      "output_model": {
        "obs": {
          "local_path": "string",
          "obs_path": "string"
        }
      },
      "reserved_time": {
        "duration": 0,
        "time_unit": "string"
      },
      "resource": {
        "flavor_id": "string",
        "main_container_customized_flavor": {
          "accelerator_num": 0,
          "cpu_core_num": 0,
          "mem_size": 0
        },
        "node_count": 0,
        "pool_group_id": "string",
        "pool_id": "string"
      },
      "retention": {
        "policy": "enabled"
      },
      "schedule_policy": {
        "preemptible": true,
        "preferred_affinity": {
          "node_affinity": [
            {
              "preference": {
                "matchExpressions": [
                  {
                    "key": "string",
                    "operator": "In",
                    "values": [
                      {}
                    ]
                  }
                ],
                "matchFields": [
                  {
                    "key": "string",
                    "operator": "In",
                    "values": [
                      {}
                    ]
                  }
                ]
              },
              "weight": 0
            }
          ]
        },
        "priority": 0,
        "required_affinity": {
          "affinity_group_level": "string",
          "affinity_group_size": 0,
          "affinity_type": "string",
          "job_level": "string",
          "node_affinity": {
            "nodeSelectorTerms": [
              {
                "matchExpressions": [
                  {
                    "key": "string",
                    "operator": "In",
                    "values": [
                      {}
                    ]
                  }
                ],
                "matchFields": [
                  {
                    "key": "string",
                    "operator": "In",
                    "values": [
                      {}
                    ]
                  }
                ]
              }
            ]
          }
        }
      },
      "volumes": [
        {
          "nfs": {
            "local_path": "string",
            "nfs_server_path": "string",
            "read_only": true
          },
          "obs": {
            "local_path": "string",
            "obs_path": "string"
          },
          "pfs": {
            "local_path": "string",
            "pfs_path": "string"
          }
        }
      ]
    },
    "tasks": [
      {
        "algorithm": {
          "boot_file": "string",
          "code_dir": "string",
          "engine": {
            "engine_id": "string",
            "engine_name": "string",
            "engine_version": "string",
            "image_url": "string",
            "run_user": "string"
          },
          "environments": {
            "{*}": "value"
          },
          "inputs": [
            {
              "description": "string",
              "local_dir": "string",
              "name": "string",
              "remote": {
                "dataset": {
                  "dataset_proportion": 0,
                  "id": "string",
                  "name": "string",
                  "obs_url": "string",
                  "service_type": "string",
                  "version_id": "string"
                },
                "obs": {
                  "obs_url": "string"
                }
              }
            }
          ],
          "job_config": {
            "engine": {
              "engine_id": "string",
              "engine_name": "string",
              "engine_version": "string",
              "image_url": "string",
              "run_user": "string"
            },
            "inputs": [
              {
                "access_method": "string",
                "description": "string",
                "local_dir": "string",
                "name": "string",
                "remote": {
                  "dataset": {
                    "dataset_proportion": 0,
                    "id": "string",
                    "name": "string",
                    "obs_url": "string",
                    "service_type": "string",
                    "version_id": "string"
                  },
                  "obs": {
                    "obs_url": "string"
                  }
                },
                "remote_constraint": [
                  {
                    "attributes": "string",
                    "data_type": "string"
                  }
                ]
              }
            ],
            "outputs": [
              {
                "access_method": "string",
                "description": "string",
                "local_dir": "string",
                "name": "string",
                "remote": {
                  "obs": {
                    "obs_url": "string"
                  }
                }
              }
            ],
            "parameters": [
              {
                "constraint": {
                  "editable": true,
                  "required": true,
                  "sensitive": true,
                  "type": "string",
                  "valid_range": [
                    {}
                  ],
                  "valid_type": "string"
                },
                "description": "string",
                "i18n_description": {
                  "description": "string",
                  "language": "string"
                },
                "name": "string",
                "value": "string"
              }
            ]
          },
          "local_code_dir": "string",
          "outputs": [
            {
              "description": "string",
              "local_dir": "string",
              "name": "string",
              "remote": {
                "obs": {
                  "obs_url": "string"
                }
              }
            }
          ],
          "working_dir": "string"
        },
        "log_export_path": {
          "obs_url": "string"
        },
        "role": "string",
        "task_resource": {
          "flavor_id": "string",
          "node_count": 0,
          "pool_id": "string"
        }
      }
    ],
    "train_type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateTrainingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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
  spec.resource.pool_name
    string    **参数解释**：训练作业选择的资源池名称。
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

### 成功响应示例（HTTP 201）

```json
{
  "algorithm": {
    "boot_file": "/cn-north-4-rse/test/moxingtest-code/test_obs_gpu.py",
    "code_dir": "/cn-north-4-rse/test/moxingtest-code/",
    "engine": {
      "engine_id": "horovod-cp36-tf-1.16.2",
      "engine_name": "Horovod",
      "engine_version": "0.16.2-TF-1.13.1-python3.6"
    },
    "id": "3f5d6706-7b67-408d-8ba0-ec08048c45ed",
    "name": "ttt-obs-gpu",
    "parameters": [
      {
        "constraint": {
          "editable": true,
          "required": true,
          "sensitive": false,
          "type": "String",
          "valid_range": [],
          "valid_type": "None"
        },
        "description": "",
        "i18n_description": null,
        "name": "input_dir",
        "value": "obs://cn-north-4-rse/test/moxingtest-dir/"
      },
      {
        "constraint": {
          "editable": true,
          "required": true,
          "sensitive": false,
          "type": "String",
          "valid_range": [],
          "valid_type": "None"
        },
        "description": "",
        "i18n_description": null,
        "name": "input_file",
        "value": "obs://cn-north-4-rse/test/moxingtest/"
      },
      {
        "constraint": {
          "editable": true,
          "required": true,
          "sensitive": false,
          "type": "Integer",
          "valid_range": [],
          "valid_type": "None"
        },
        "description": "",
        "i18n_description": null,
        "name": "large_file_method",
        "value": "1"
      }
    ],
    "policies": {}
  },
  "kind": "job",
  "metadata": {
    "create_time": 1637045545982,
    "description": "This is a ModelArts job",
    "id": "425b7087-83de-49ed-9e40-5bb642be956f",
    "name": "TestModelArtsJob",
    "user_name": "",
    "workspace_id": "0"
  },
  "spec": {
    "log_export_path": {},
    "resource": {
      "flavor_detail": {
        "billing": {
          "code": "modelarts.vm.gpu.free",
          "unit_num": 1
        },
        "flavor_info": {
          "cpu": {
            "arch": "x86",
            "core_num": 8
          },
          "gpu": {
            "memory": "32GB",
            "product_name": "GP-Vnt1",
            "unit_num": 1
          },
          "memory": {
            "size": 64,
            "unit": "GB"
          }
        },
        "flavor_type": "GPU"
      },
      "flavor_id": "modelarts.p3.large.public.free",
      "flavor_name": "Computing GPU(Vnt1) instance",
      "node_count": 1,
      "policy": "regular"
    }
  },
  "status": {
    "duration": 0,
    "node_count_metrics": null,
    "phase": "Creating",
    "secondary_phase": "Creating",
    "start_time": 0,
    "tasks": [
      "worker-0",
      "server-0"
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.2755",
  "error_msg": "algorithm not found.",
  "error_solution": "Check whether the training project information in the request is valid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
