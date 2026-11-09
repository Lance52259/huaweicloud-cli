# ListTrainingJobs

根据指定查询条件查询用户创建的训练作业列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/training-job-searches`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --filters.[N].key
    optional    string    body    分组条件键值。
  --filters.[N].operator
    optional    string    body    分组条件键值键关系，支持between（范围）、like（类似）、in（包含）、not（非）。
  --filters.[N].value.[N]
    optional    array<string>    body    分组条件键对应值。
  --group_by
    optional    string    body    查询作业要搜索的分组条件。
  --host_ips.[N]
    optional    array<string>    body    **参数解释**：按训练实例所在节点宿主机 IP 筛选训练作业列表。
    **约束限制**：
      - 最多 10 个 IP；
      - 每个元素须为合法 IPv4/IPv6 地址；
      - 传入本参数时须同时满足 `filters` 中 `create_time` 条件：未传则默认最近 31 天，时间跨度不得超过 31 天。
    **匹配规则**：
      - 多个 IP 之间为 **OR**（命中任一 IP 即匹配）
    **取值范围**：不涉及。
    **默认取值**：不传则不按 IP 筛选。
  --limit
    optional    integer    body    查询作业的每页条目数。最小为1，最大为50。
  --offset
    optional    integer    body    查询作业的页数，最小为0。例如设置为0，则表示从第一页开始查询。
  --order
    optional    string    body    查询作业排列顺序，默认为“desc”，降序排序。也可以选择对应的“asc”，升序排序。
  --sort_by
    optional    string    body    查询作业排列顺序的指标。默认使用create_time排序。
  --tags.[N].key
    optional    string    body    **参数解释**：标签键。
    **约束限制**：
      - 必填；
      - 长度 1~128；
      - 首尾不可为空格；
      - 仅支持字母、数字、空格及 `_ . : = + - @`。
    **取值范围**：符合标签键命名规范的字符串。
    **默认取值**：不涉及。
  --tags.[N].values.[N]
    optional    array<string>    body    **参数解释**：标签值列表，与 `key` 组合用于筛选作业。
    **约束限制**：
      - 非必填；
      - 最多 10 个值；
      - 单个值长度 0~255；
      - 仅支持字母、数字、空格及 `_ . : / = + - @`。
    **取值范围**：
      - 传具体值：匹配 `key=value` 的作业；
      - 不传、传空数组或空字符串：匹配带有该 `key` 的作业（不限 value）。
    **默认取值**：不涉及。
  --train_type
    optional    string    body    **参数解释**：在开启自定义作业和精调作业联合查询时，只显示自定义或精调作业。
    **约束限制**：不涉及。
    **取值范围**：
      - job: 只查自定义作业
      - ftjob : 只查精调作业
    **默认取值**：不涉及。
  --workspace_id
    optional    string    body    参数解释：工作空间ID。
    约束限制：不涉及。
    取值范围：0或长度为32的字符串。
    默认取值：0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts ListTrainingJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListTrainingJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts ListTrainingJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    查询到当前用户名下的所有作业总数。
  count
    integer    查询到当前用户名下的所有符合查询条件的作业总数。
  limit
    integer    查询作业的每页条目数。最小为1，最大为50。
  offset
    integer    查询作业的页数，最小为0。例如设置为0，则表示从第一页开始查询。
  sort_by
    string    查询作业排列顺序的指标。默认使用create_time排序。
  order
    string    查询作业排列顺序，默认为“desc”，降序排序。也可以选择对应的“asc”，升序排序。
  group_by
    string    查询作业要搜索的分组条件。
  workspace_id
    string    作业所处的工作空间，默认值为“0”。
  ai_project
    string    作业所属的ai项目，默认值为"default-ai-project"。
  train_type
    string    **参数解释**：在开启自定义作业和精调作业联合查询时，只显示自定义或精调作业。
    **取值范围**：
        - job: 只查自定义作业
        - ftjob : 只查精调作业
  items.[N].kind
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
  items.[N].metadata.id
    string    **参数解释**：训练作业ID，创建成功后由ModelArts生成返回，无需填写。
    **取值范围**：不涉及。
  items.[N].metadata.name
    string    **参数解释**：训练作业名称。
    **取值范围**：限制为1-64位只含数字、字母、下划线和中划线的名称。
  items.[N].metadata.workspace_id
    string    **参数解释**：指定作业所处的工作空间。
    **取值范围**：不涉及。
  items.[N].metadata.description
    string    **参数解释**：对训练作业的描述。
    **取值范围**：不涉及。
  items.[N].metadata.create_time
    integer    **参数解释**：训练作业创建时间戳，单位为毫秒，创建成功后由ModelArts生成返回，无需填写。
    **取值范围**：不涉及。
  items.[N].metadata.user_name
    string    **参数解释**：训练作业创建用户的用户名，创建成功后由ModelArts生成返回，无需填写。
    **取值范围**：不涉及。
  items.[N].metadata.annotations.{*}
    string    **参数解释**：训练作业高级功能配置。
  items.[N].metadata.training_experiment_reference.name
    string    **参数解释**：实验名称。
    **约束限制**：最大长度64，不支持特殊字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  items.[N].metadata.training_experiment_reference.id
    string    **参数解释**：实验ID。
    **取值范围**：不涉及。
  items.[N].metadata.training_experiment_reference.serial_number
    string    **参数解释**：当前训练作业在所属的训练实验中的序号。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：默认为0。
  items.[N].status.phase
    string    训练作业一级状态。可选值如下：
    - Creating：创建中
    - Pending：等待中
    - Running：运行中
    - Failed：运行失败
    - Completed：已完成
    - Terminating：停止中
    - Terminated：已停止
    - Abnormal：异常
  items.[N].status.secondary_phase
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
  items.[N].status.duration
    integer    训练作业运行时长，单位为毫秒。
  items.[N].status.node_count_metrics.[N].[N]
    array<integer>    -
  items.[N].status.tasks.[N]
    array<string>    训练作业子任务名称。
  items.[N].status.start_time
    integer    训练作业开始时间，格式为时间戳。
  items.[N].status.task_statuses.[N].task
    string    训练作业子任务名称。
  items.[N].status.task_statuses.[N].exit_code
    integer    训练作业子任务退出码。
  items.[N].status.task_statuses.[N].message
    string    训练作业子任务错误消息。
  items.[N].status.running_records.[N].start_at
    integer    本次运行开始时间的unix时间戳，单位为秒(s)。
  items.[N].status.running_records.[N].end_at
    integer    本次运行结束时间的unix时间戳，单位为秒(s)。
  items.[N].status.running_records.[N].xpu_start_at
    integer    **参数解释**：本次运行加速卡启动时间的unix时间戳，单位为秒(s)。
    **取值范围**：不涉及。
  items.[N].status.running_records.[N].start_type
    string    本地运行的启动方式：
    - init_or_rescheduled：代表本次启动为被调度后的首次运行，包括初次启动及调度恢复后的运行。
    - restarted：代表本次启动非被调度后的首次运行，为进程重启后的运行。
  items.[N].status.running_records.[N].end_reason
    string    本次运行结束原因。
  items.[N].status.running_records.[N].end_related_task
    string    引发本次运行结束的task worker ID(如worker-0)。
  items.[N].status.running_records.[N].end_recover
    string    本次运行结束后所采取的故障容忍策略，枚举值如下：
    - npu_proc_restart: NPU原地热恢复
    - gpu_proc_restart: GPU原地热恢复
    - proc_restart: 进程原地重启
    - pod_reschedule: Pod级重调度
    - job_reschedule: Job级重调度
    - job_reschedule_with_taint: 隔离式Job重调度
  items.[N].status.running_records.[N].end_recover_before_downgrade
    string    本次运行结束后在故障容忍策略降级前所采取的容忍策略，取值范围同end_recover。
  items.[N].status.running_records.[N].recover_records.[N].recover_start_at
    integer    **参数描述**：本次故障容忍策略开始执行时间的unix时间戳，单位为秒(s)，同时也是故障发生时间。
    **取值范围**：不涉及。
  items.[N].status.running_records.[N].recover_records.[N].recover_end_at
    integer    **参数描述**：本次故障容忍策略结束时间的unix时间戳，单位为秒(s)。
    **取值范围**：不涉及。
  items.[N].status.running_records.[N].recover_records.[N].recover
    string    **参数描述**：本次故障容忍策略。
    **取值范围**：枚举值如下：
    - npu_step_retry: Step重计算
    - npu_proc_restart: NPU原地热恢复
    - proc_restart: 进程原地重启
    - pod_reschedule: Pod级重调度
    - job_reschedule: Job级重调度
    - job_reschedule_with_taint: 隔离式Job重调度
  items.[N].status.running_records.[N].recover_records.[N].fault_scenario
    string    **参数描述**：本次故障场景。
    **取值范围**：枚举值如下：
    - chip_fault: 芯片故障
    - node_fault: 节点故障
    - job_failed: 作业失败退出
    - job_hanged: 作业卡死
    - job_subhealth: 作业亚健康
    - error_in_log: 日志异常
  items.[N].status.running_records.[N].recover_records.[N].reason
    string    **参数描述**：本次故障原因。
    **取值范围**：不涉及。
  items.[N].status.running_records.[N].recover_records.[N].related_task
    string    **参数描述**：引发本次运行结束的task worker ID(如worker-0)。
    **取值范围**：不涉及。
  items.[N].status.running_records.[N].recover_records.[N].recover_result
    string    **参数描述**：本次故障执行结果。
    **取值范围**：枚举值如下：
    - recovering: 执行中
    - success: 成功
    - failed: 失败
    - downgrade: 策略降级
    - terminated: 策略被终止
    - quotaExceeded: 策略执行次数超限制
  items.[N].status.retention_time
    integer    **参数解释**：作业已经保留时长。
    **约束限制**：仅当创建训练作业时，设置了`reserved_time`时返回。
    **取值范围**：不涉及。
       **默认取值**：不涉及。
  items.[N].status.task_ips.[N].task
    string    Task 名称，如 worker-0。
  items.[N].status.task_ips.[N].ip
    string    Task IP 地址。
  items.[N].status.task_ips.[N].host_ip
    string    宿主机 IP。
    **约束限制**：仅专属资源池作业返回；公共资源池作业该字段为空。
  items.[N].status.task_ips.[N].schedule_count
    integer    当前 Task 的第几次调度，默认 1。
    重调度、抢占等场景下递增。
  items.[N].algorithm.id
    string    训练作业算法。目前支持三种形式：
      - id：只取算法的id；
      - subscription_id+item_version_id：取算法的订阅id和版本id；
      - code_dir+boot_file：取训练作业的代码目录和启动文件。
  items.[N].algorithm.name
    string    算法名称。
  items.[N].algorithm.subscription_id
    string    订阅算法的订阅ID。应与item_version_id一同出现。
  items.[N].algorithm.item_version_id
    string    订阅算法的版本。应与subscription_id一同出现。
  items.[N].algorithm.code_dir
    string    训练作业的代码目录。如：“/usr/app/”。应与boot_file一同出现，如果boot_file已经填入id或subscription_id+item_version_id，则无需填写此参数。
  items.[N].algorithm.boot_file
    string    训练作业的代码启动文件，需要在代码目录下。如：“/usr/app/boot.py”。应与code_dir一同出现，如果code_dir已经填入id或subscription_id+item_version_id，则无需填写此参数。
  items.[N].algorithm.autosearch_config_path
    string    自动化搜索作业的yaml配置路径，需要提供一个OBS路径。如：“obs://bucket/file.yaml”。
  items.[N].algorithm.autosearch_framework_path
    string    自动化搜索作业的框架代码目录，需要提供一个OBS路径。如：“obs://bucket/files/”。
  items.[N].algorithm.command
    string    自定义镜像训练作业的自定义镜像的容器的启动命令。例如python train.py。
  items.[N].algorithm.parameters.[N].name
    string    参数名称。
  items.[N].algorithm.parameters.[N].value
    string    参数值。
  items.[N].algorithm.parameters.[N].description
    string    参数描述信息。
  items.[N].algorithm.parameters.[N].constraint.type
    string    参数种类。
  items.[N].algorithm.parameters.[N].constraint.editable
    boolean    是否可编辑。
  items.[N].algorithm.parameters.[N].constraint.required
    boolean    是否必须。
  items.[N].algorithm.parameters.[N].constraint.sensitive
    boolean    是否敏感。该功能暂未实现。
  items.[N].algorithm.parameters.[N].constraint.valid_type
    string    有效种类。
  items.[N].algorithm.parameters.[N].constraint.valid_range.[N]
    array<string>    有效范围。
  items.[N].algorithm.parameters.[N].i18n_description.language
    string    国际语种[，可选值如下：
    - zh-cn（中文）
    - en-us（英文）](tag:hc,hk)
  items.[N].algorithm.parameters.[N].i18n_description.description
    string    国际化语种的描述信息。
  items.[N].algorithm.policies.auto_search.skip_search_params
    string    需要排除的超参组合。
  items.[N].algorithm.policies.auto_search.reward_attrs.[N].name
    string    指标名称。
  items.[N].algorithm.policies.auto_search.reward_attrs.[N].mode
    string    搜索方向。
    - max指定时表示指标值越大越好；
    - min指定时表示指标值越小越好。
  items.[N].algorithm.policies.auto_search.reward_attrs.[N].regex
    string    指标正则表达式。
  items.[N].algorithm.policies.auto_search.search_params.[N].name
    string    超参名称。
  items.[N].algorithm.policies.auto_search.search_params.[N].param_type
    string    参数类型。
    - continuous：指定时表示这个超参是连续类型的。连续类型的超参在算法使用于训练作业时，控制台显示为输入框。
    - discrete：指定时表示这个超参是离散类型的。离散类型的超参在算法使用于训练作业时，控制台显示为下拉选择框架。
  items.[N].algorithm.policies.auto_search.search_params.[N].lower_bound
    string    超参下界。
  items.[N].algorithm.policies.auto_search.search_params.[N].upper_bound
    string    超参上界。
  items.[N].algorithm.policies.auto_search.search_params.[N].discrete_points_num
    string    连续型超参离散化取值个数。
  items.[N].algorithm.policies.auto_search.search_params.[N].discrete_values.[N]
    array<string>    离散型超参的取值列表。
  items.[N].algorithm.policies.auto_search.algo_configs.[N].name
    string    搜索算法名称。
  items.[N].algorithm.policies.auto_search.algo_configs.[N].params.[N].key
    string    参数键。
  items.[N].algorithm.policies.auto_search.algo_configs.[N].params.[N].value
    string    参数值。
  items.[N].algorithm.policies.auto_search.algo_configs.[N].params.[N].type
    string    参数种类。
  items.[N].algorithm.inputs.[N].name
    string    **参数解释**：数据输入通道名称。
    **取值范围**：不涉及。
  items.[N].algorithm.inputs.[N].description
    string    **参数解释**：数据输入通道描述信息。
    **取值范围**：不涉及。
  items.[N].algorithm.inputs.[N].local_dir
    string    **参数解释**：数据输入通道映射的容器本地路径。例如，“/home/ma-user/modelarts/inputs/data_url_0”。
    **取值范围**：不涉及。
  items.[N].algorithm.inputs.[N].access_method
    string    **参数解释**：数据输入通道路径（local_dir）的下发方式。
    **取值范围**：
    - parameter：超参形式
    - env：环境变量形式
  items.[N].algorithm.inputs.[N].remote.dataset.id
    string    **参数解释**：训练作业的数据集ID。
    **取值范围**：不涉及。
  items.[N].algorithm.inputs.[N].remote.dataset.version_id
    string    **参数解释**：训练作业的数据集版本ID。
    **约束限制**：使用旧版数据集即service_type不为V3时必填。
    **取值范围**：不涉及。
  items.[N].algorithm.inputs.[N].remote.dataset.obs_url
    string    **参数解释**：训练作业需要的数据集OBS路径URL，ModelArts会通过数据集ID和数据集版本ID自动解析生成。如：“/usr/data/”。
    **取值范围**：不涉及。
  items.[N].algorithm.inputs.[N].remote.dataset.service_type
    string    **参数解释**：数据集服务类型。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：取值为V3时表示使用的是资产服务提供的数据集，其他表示旧版数据集。
  items.[N].algorithm.inputs.[N].remote.dataset.name
    string    **参数解释**：训练作业的数据集名称。
    **取值范围**：不涉及。
  items.[N].algorithm.inputs.[N].remote.obs.obs_url
    string    **参数解释**：训练作业需要的数据集OBS路径URL。如：“/usr/data/”。
    **取值范围**：不涉及。
  items.[N].algorithm.inputs.[N].remote_constraint.[N].data_type
    string    **参数解释**：数据输入类型，包括数据存储位置、数据集两种方式。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  items.[N].algorithm.inputs.[N].remote_constraint.[N].attributes
    string    **参数解释**：相关属性。
    **约束限制**：不涉及。
    **取值范围**：
    数据输入为数据集时：
      - data_format：数据格式
      - data_segmentation：数据切分方式
      - dataset_type：标注类型
    
    **默认取值**：不涉及。
  items.[N].algorithm.outputs.[N].name
    string    **参数解释**：数据输出通道名称。
    **取值范围**：不涉及。
  items.[N].algorithm.outputs.[N].description
    string    **参数解释**：数据输出通道描述信息。
    **取值范围**：不涉及。
  items.[N].algorithm.outputs.[N].local_dir
    string    **参数解释**：数据输出通道映射的容器本地路径。
    **取值范围**：不涉及。
  items.[N].algorithm.outputs.[N].access_method
    string    **参数解释**：数据输入通道路径（local_dir）的下发方式。
    **取值范围**：
    - parameter：超参形式
    - env：环境变量形式
  items.[N].algorithm.outputs.[N].remote.obs.obs_url
    string    **参数解释**：数据实际输出到OBS的路径。
    **取值范围**：不涉及。
  items.[N].algorithm.engine.engine_id
    string    **参数解释**：训练作业选择的引擎规格ID。
    **取值范围**：不涉及。
  items.[N].algorithm.engine.engine_name
    string    **参数解释**：训练作业选择的引擎规格名称。
    **取值范围**：不涉及。
  items.[N].algorithm.engine.engine_version
    string    **参数解释**：训练作业选择的引擎规格版本。
    **取值范围**：不涉及。
  items.[N].algorithm.engine.image_url
    string    **参数解释**：训练作业选择的自定义镜像地址，地址从swr服务获取。
    **取值范围**：不涉及。
  items.[N].algorithm.engine.install_sys_packages
    boolean    **参数解释**：是否需要安装训练平台指定的 moxing 版本。
    **取值范围**：
    - true：需要
    - false：不需要
  items.[N].algorithm.engine.image_repo_id
    string    **参数解释**：SWR企业仓实例ID，使用企业仓镜像时需传入。
    **取值范围**：不涉及。
  items.[N].algorithm.local_code_dir
    string    算法的代码目录下载到训练容器内的本地路径。规则如下：
    - 必须为/home下的目录；
    - v1兼容模式下，当前字段不生效；
    - 当code_dir以file://为前缀时，当前字段不生效。
  items.[N].algorithm.working_dir
    string    运行算法时所在的工作目录。规则：v1兼容模式下，当前字段不生效。
  items.[N].algorithm.environments.[N].{*}
    string    -
  items.[N].algorithm.summary.log_type
    string    **参数解释**：训练作业可视化日志类型，配置后训练作业可作为可视化作业数据源。
    **取值范围**：
    - tensorboard：输出TensorBoard可视化工具类型的日志
    - mindstudio-insight：输出mindstudio-insight可视化工具类型的日志
  items.[N].algorithm.summary.log_dir.pfs.pfs_path
    string    **参数解释**：obs并行文件系统路径url。
    **取值范围**：不涉及。
  items.[N].algorithm.summary.data_sources.[N].job.job_id
    string    **参数解释**：训练作业id。
    **取值范围**：不涉及。
  items.[N].tasks.[N].role
    string    任务角色，该功能暂未支持。
  items.[N].tasks.[N].algorithm.code_dir
    string    算法启动文件所在目录绝对路径。
  items.[N].tasks.[N].algorithm.boot_file
    string    算法启动文件绝对路径。
  items.[N].tasks.[N].algorithm.inputs.name
    string    数据输入通道名称。
  items.[N].tasks.[N].algorithm.inputs.local_dir
    string    数据输入输出通道映射的容器本地路径。
  items.[N].tasks.[N].algorithm.inputs.remote.obs.obs_url
    string    数据实际输出到OBS的路径。
  items.[N].tasks.[N].algorithm.outputs.name
    string    数据输出通道名称。
  items.[N].tasks.[N].algorithm.outputs.local_dir
    string    数据输出通道映射的容器本地路径。
  items.[N].tasks.[N].algorithm.outputs.remote.obs.obs_url
    string    数据实际输出到OBS的路径。
  items.[N].tasks.[N].algorithm.outputs.mode
    string    数据传输模式，默认为“upload_periodically”。
  items.[N].tasks.[N].algorithm.outputs.period
    string    数据传输周期，默认为30s。
  items.[N].tasks.[N].algorithm.engine.engine_id
    string    引擎规格的ID。如“caffe-1.0.0-python2.7”。
  items.[N].tasks.[N].algorithm.engine.engine_name
    string    引擎规格的名称。如“Caffe”。
  items.[N].tasks.[N].algorithm.engine.engine_version
    string    引擎规格的版本。对一个引擎名称，有多个版本的引擎，如使用python2.7的"Caffe-1.0.0-python2.7"等。
  items.[N].tasks.[N].algorithm.engine.v1_compatible
    boolean    是否为v1兼容模式。
  items.[N].tasks.[N].algorithm.engine.run_user
    string    引擎默认启动用户uid。
  items.[N].tasks.[N].algorithm.engine.image_url
    string    算法选择的自定义镜像地址。
  items.[N].tasks.[N].algorithm.local_code_dir
    string    算法的代码目录下载到训练容器内的本地路径。规则如下：
    - 必须为/home下的目录；
    - v1兼容模式下，当前字段不生效；
    - 当code_dir以file://为前缀时，当前字段不生效。
  items.[N].tasks.[N].algorithm.working_dir
    string    运行算法时所在的工作目录。规则：v1兼容模式下，当前字段不生效。
  items.[N].tasks.[N].algorithm.environments.{*}
    string    **参数解释**：训练作业相关的环境变量。
    **取值范围**：不涉及。
  items.[N].tasks.[N].task_resource.pool_id
    string    **参数解释**：训练作业选择的资源池ID。
    **取值范围**：不涉及。
  items.[N].tasks.[N].task_resource.flavor_id
    string    资源规格的ID。
  items.[N].tasks.[N].task_resource.flavor_name
    string    资源规格的名称。
  items.[N].tasks.[N].task_resource.max_num
    integer    资源规格的最大节点数。
  items.[N].tasks.[N].task_resource.flavor_type
    string    资源规格的类型。可选值如下：
    - CPU
    - GPU
    - [Ascend](tag:hc,hk,fcs_super)
  items.[N].tasks.[N].task_resource.billing.code
    string    **参数解释**：计费码。
    **取值范围**：不涉及。
  items.[N].tasks.[N].task_resource.billing.unit_num
    integer    **参数解释**：计费单元。
    **取值范围**：不涉及。
  items.[N].tasks.[N].task_resource.flavor_info.max_num
    integer    可以选择的最大节点数量（max_num，为1代表不支持分布式）。
  items.[N].tasks.[N].task_resource.flavor_info.cpu.arch
    string    cpu架构。
  items.[N].tasks.[N].task_resource.flavor_info.cpu.core_num
    integer    核数。
  items.[N].tasks.[N].task_resource.flavor_info.gpu.unit_num
    integer    gpu卡数。
  items.[N].tasks.[N].task_resource.flavor_info.gpu.product_name
    string    产品名。
  items.[N].tasks.[N].task_resource.flavor_info.gpu.memory
    string    内存。
  items.[N].tasks.[N].task_resource.flavor_info.npu.unit_num
    string    npu卡数。
  items.[N].tasks.[N].task_resource.flavor_info.npu.product_name
    string    产品名。
  items.[N].tasks.[N].task_resource.flavor_info.npu.memory
    string    内存。
  items.[N].tasks.[N].task_resource.flavor_info.memory.size
    integer    内存大小。
  items.[N].tasks.[N].task_resource.flavor_info.memory.unit
    string    内存单元数。
  items.[N].tasks.[N].task_resource.flavor_info.disk.size
    integer    磁盘大小。
  items.[N].tasks.[N].task_resource.flavor_info.disk.unit
    string    磁盘大小单位。
  items.[N].tasks.[N].task_resource.attributes.{*}
    string    其他规格属性。
  items.[N].tasks.[N].log_export_path.obs_url
    string    **参数解释**：训练作业日志保存OBS路径。
  items.[N].spec.resource.policy
    string    **参数解释**：训练作业资源规格模式。
    **取值范围**：
    - regular：标准模式
  items.[N].spec.resource.flavor_id
    string    **参数解释**：训练作业资源规格id。
    **取值范围**：CPU规格专属资源池不支持指定flavor_id。GPU/Ascend规格专属资源池可选取值如下：
    - modelarts.pool.visual.xlarge（1卡）
    - modelarts.pool.visual.2xlarge（2卡）
    - modelarts.pool.visual.4xlarge（4卡）
    - modelarts.pool.visual.8xlarge（8卡）
  items.[N].spec.resource.flavor_name
    string    **参数解释**：使用flavor_id时，由ModelArts返回的只读规格名称。
    **取值范围**：不涉及。
  items.[N].spec.resource.node_count
    integer    **参数解释**：训练作业选择的资源副本数。
    **取值范围**：不涉及。
  items.[N].spec.resource.pool_id
    string    **参数解释**：训练作业选择的资源池ID。
    **取值范围**：不涉及。
  items.[N].spec.resource.pool_name
    string    **参数解释**：训练作业选择的资源池名称。
    **取值范围**：不涉及。
  items.[N].spec.resource.pool_group_id
    string    **参数解释**：训练作业选择的资源池联邦ID。
    **取值范围**：不涉及。
  items.[N].spec.resource.flavor_detail.flavor_type
    string    资源规格的类型。可选值如下：
    - CPU
    - GPU
    - [Ascend](tag:hc,hk,fcs_super)
  items.[N].spec.resource.flavor_detail.billing.code
    string    **参数解释**：计费码。
    **取值范围**：不涉及。
  items.[N].spec.resource.flavor_detail.billing.unit_num
    integer    **参数解释**：计费单元。
    **取值范围**：不涉及。
  items.[N].spec.resource.flavor_detail.flavor_info.max_num
    integer    可以选择的最大节点数量（max_num，为1代表不支持分布式）。
  items.[N].spec.resource.flavor_detail.flavor_info.cpu.arch
    string    cpu架构。
  items.[N].spec.resource.flavor_detail.flavor_info.cpu.core_num
    integer    核数。
  items.[N].spec.resource.flavor_detail.flavor_info.gpu.unit_num
    integer    gpu卡数。
  items.[N].spec.resource.flavor_detail.flavor_info.gpu.product_name
    string    产品名。
  items.[N].spec.resource.flavor_detail.flavor_info.gpu.memory
    string    内存。
  items.[N].spec.resource.flavor_detail.flavor_info.npu.unit_num
    string    npu卡数。
  items.[N].spec.resource.flavor_detail.flavor_info.npu.product_name
    string    产品名。
  items.[N].spec.resource.flavor_detail.flavor_info.npu.memory
    string    内存。
  items.[N].spec.resource.flavor_detail.flavor_info.memory.size
    integer    内存大小。
  items.[N].spec.resource.flavor_detail.flavor_info.memory.unit
    string    内存单元数。
  items.[N].spec.resource.flavor_detail.flavor_info.disk.size
    string    磁盘大小。
  items.[N].spec.resource.flavor_detail.flavor_info.disk.unit
    string    磁盘大小单位，一般为GB。
  items.[N].spec.resource.main_container_allocated_resources.cpu_arch
    string    **参数解释**： cpu架构。
    **取值范围**： 不涉及。
  items.[N].spec.resource.main_container_allocated_resources.cpu_core_num
    number    **参数解释**： 核数。
    **取值范围**： 不涉及。
  items.[N].spec.resource.main_container_allocated_resources.mem_size
    number    **参数解释**： 内存信息。
    **取值范围**： 不涉及。
  items.[N].spec.resource.main_container_allocated_resources.accelerator_num
    number    **参数解释**： 加速卡卡数。
    **取值范围**： 不涉及。
  items.[N].spec.resource.main_container_allocated_resources.accelerator_type
    string    **参数解释**： 加速卡类型。如：ascend-Snt9b，ascend-snt9c等
    **取值范围**： 不涉及。
  items.[N].spec.resource.main_container_customized_flavor.cpu_core_num
    number    **参数解释**：cpu核数。
    **取值范围**：大于零。
  items.[N].spec.resource.main_container_customized_flavor.mem_size
    number    **参数解释**：内存大小。
    **取值范围**：大于零。
  items.[N].spec.resource.main_container_customized_flavor.accelerator_num
    number    **参数解释**：加速卡卡数。
    **取值范围**：大于等于零。
  items.[N].spec.volumes.[N].nfs.nfs_server_path
    string    **参数解释**：nfs服务端路径，如：“10.10.10.10:/example/path”。
    **取值范围**：不涉及。
  items.[N].spec.volumes.[N].nfs.local_path
    string    **参数解释**：挂载到训练容器中的路径，如：“/example/path”。
    **取值范围**：不涉及。
  items.[N].spec.volumes.[N].nfs.read_only
    boolean    **参数解释**：nfs挂载卷在容器中是否只读。
    **取值范围**：
    - true：只读
    - false：非只读
  items.[N].spec.log_export_path.obs_url
    string    **参数解释**：训练作业日志保存的OBS地址，如：“obs://example/path”。
    **取值范围**：不涉及。
  items.[N].spec.log_export_path.host_path
    string    **参数解释**：训练作业日志保存的宿主机的路径，如：“/example/path”。
    **取值范围**：不涉及。
  items.[N].spec.schedule_policy.required_affinity.affinity_type
    string    **参数解释**：亲和调度策略。
    **取值范围**：
    - cabinet：强整柜调度
    - hyperinstance：超节点亲和调度
  items.[N].spec.schedule_policy.required_affinity.job_level
    string    **参数解释**：作业整体的网络拓扑约束。
    **约束限制**：affinity_type为networkTopology时有效，系统会将作业的所有task调度至不高于job_level层的节点组中。
    用户向超节点资源池投递训练作业，如果未设置作业整体的网络拓扑约束，系统会默认赋值为cluster。
    **取值范围**：
    - cluster：资源池级
    - hyperinstanceGroup: 超节点级
    
    **默认取值**：默认值cluster。
  items.[N].spec.schedule_policy.required_affinity.affinity_group_size
    integer    **参数解释**：亲和组大小。
    **取值范围**：不涉及。
  items.[N].spec.schedule_policy.required_affinity.affinity_group_level
    string    **参数解释**：亲和组的网络拓扑约束。
    **约束限制**：affinity_type为networkTopology时有效，系统会将affinity_group_size个task组成的亲和组调度至不高于affinity_group_level层的节点组中。
    用户向超节点资源池投递训练作业，如果未设置亲和组的网络拓扑约束，系统会默认赋值为hyperinstanceGroup。
    **取值范围**：
    - hyperinstance：超节点级
    - slice: 柜级
    
    **默认取值**：默认值hyperinstanceGroup。
  items.[N].spec.schedule_policy.priority
    integer    **参数解释**：训练作业优先级。
    **取值范围**：0-3
  items.[N].spec.schedule_policy.preemptible
    boolean    **参数解释**：是否可以被抢占。
    **取值范围**：
    - true：可以被抢占
    - false：不可以被抢占
  items.[N].spec.custom_metrics.[N].exec.command.[N]
    array<string>    **参数解释**： 命令行方式采集指标。
    **取值范围**： 不涉及。
  items.[N].spec.custom_metrics.[N].http_get.path
    string    **参数解释**： http获取指标的url路径，与下面的端口必须同时填或者不填。
    **取值范围**： 不涉及。
  items.[N].spec.custom_metrics.[N].http_get.port
    integer    **参数解释**： http获取指标的端口，与上面的url路径必须同时填或者不填。
    **取值范围**： 不涉及。
  items.[N].spec.output_model.obs.obs_path
    string    **参数解释**：自定义训练作业产物保存的OBS地址，如：“obs://example/path”。
    **取值范围**：不涉及。
  items.[N].spec.output_model.obs.local_path
    string    **参数解释**：自定义训练作业产物保存的宿主机的路径，如：“/example/path”。
    **取值范围**：不涉及。
  items.[N].spec.asset_model.id
    string    **参数解释**：模型id。
    **取值范围**：不涉及。
  items.[N].spec.asset_model.name
    string    **参数解释**：模型名称。
    **取值范围**：不涉及。
  items.[N].spec.asset_model.code
    string    **参数解释**：模型名称。
    **取值范围**：不涉及。
  items.[N].spec.asset_model.version
    string    **参数解释**：模型发布版本。
    **取值范围**：不涉及。
  items.[N].spec.asset_model.location
    string    **参数解释**：模型发布地址。
    **取值范围**：不涉及。
  items.[N].spec.asset_model.desc
    string    **参数解释**：模型描述。
    **取值范围**：不涉及。
  items.[N].spec.asset_model.series
    string    **参数解释**：模型品牌。
    **取值范围**：不涉及。
  items.[N].spec.asset_model.type
    string    **参数解释**：模型类型。
    **取值范围**：不涉及。
  items.[N].endpoints.ssh.key_pair_names.[N]
    array<string>    SSH密钥对名称，可以在云服务器控制台（ECS）“密钥对”页面创建和查看。
  items.[N].endpoints.ssh.task_urls.[N].task
    string    训练作业的任务ID。
  items.[N].endpoints.ssh.task_urls.[N].url
    string    训练作业SSH连接地址。
  items.[N].endpoints.jupyter_lab.url
    string    训练作业的JupyterLab地址。
  items.[N].endpoints.jupyter_lab.token
    string    训练作业的JupyterLab token。
  items.[N].endpoints.tensorboard.url
    string    **参数解释**：训练作业的Tensorboard地址。
    **取值范围**：不涉及。
  items.[N].endpoints.tensorboard.token
    string    **参数解释**：训练作业的Tensorboard token。
    **取值范围**：不涉及。
  items.[N].endpoints.mindstudio_insight.url
    string    **参数解释**：训练作业的MindStudio Insight地址。
    **取值范围**：不涉及。
  items.[N].endpoints.mindstudio_insight.token
    string    **参数解释**：训练作业的MindStudio Insight token。
    **取值范围**：不涉及。
  items.[N].ftjob_config.ft_job_uuid
    string    模型ID
  items.[N].ftjob_config.ft_train_type
    string    模型训练类型
  items.[N].ftjob_config.model_type
    string    模型类型
  items.[N].ftjob_config.train_output_path
    string    训练作业输出路径
  items.[N].ftjob_config.train_process
    number    训练作业进度
  items.[N].ftjob_config.checkpoint_id
    string    断点ID
  items.[N].ftjob_config.task_env.envs.[N].label
    string    标签
  items.[N].ftjob_config.task_env.envs.[N].des
    string    描述信息
  items.[N].ftjob_config.task_env.envs.[N].env_name
    string    环境变量名称
  items.[N].ftjob_config.task_env.envs.[N].env_type
    string    环境变量类型
  items.[N].ftjob_config.task_env.envs.[N].value
    string    环境变量值
  items.[N].ftjob_config.task_env.envs.[N].modifiable
    boolean    环境变量是否可修改
  items.[N].ftjob_config.task_env.envs.[N].displayable
    boolean    环境变量是否展示
  items.[N].ftjob_config.task_env.envs.[N].used_steps.[N]
    array<string>    环境变量使用阶段
  items.[N].ftjob_config.checkpoint_config.checkpoint_id
    string    断点ID
  items.[N].ftjob_config.checkpoint_config.save_checkpoints_max
    integer    保存续训任务的步数。
    0：关闭不保，-1：自动无限制。
  items.[N].ftjob_config.checkpoint_config.skipped_steps
    integer    跳过步数，0表示不跳过。
  items.[N].ftjob_config.checkpoint_config.restore_training
    integer    是否续训任务。 
    0：非续训,，1:续训。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
