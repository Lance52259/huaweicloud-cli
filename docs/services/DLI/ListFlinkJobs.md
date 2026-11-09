# ListFlinkJobs

查询当前用户的作业列表，可以根据作业ID作为ID，查询大于ID或小于ID的限定条数的作业，默认查询全部状态的作业，也可以设定运行中或其他状态条件。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/streaming/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_type
    optional    string    query    参数解释:  作业类型 示例: flink_jar_job
    约束限制:  无
    取值范围: flink_sql_job（flink sql作业） flink_opensource_sql_job（flink opensource sql作业） flink_sql_edge_job（flink sql边缘作业） flink_jar_job（flink自定义作业）
    默认取值: 无
  --limit
    optional    integer    query    参数解释:  返回的数据条数。默认为10 示例: 100
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 10
  --name
    optional    string    query    参数解释:  作业名称 示例: myjob
    约束限制:  长度在[0,57]的字符串
    取值范围: 无
    默认取值: 无
  --offset
    optional    integer    query    参数解释:  作业偏移量 示例: 10000
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 0
  --order
    optional    string    query    参数解释:  查询结果排序 示例: asc
    约束限制:  无
    取值范围: asc desc
    默认取值: desc
  --queue_name
    optional    string    query    参数解释:  队列名称 示例: queue1
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --root_job_id
    optional    integer    query    参数解释:  边缘父作业ID, 用于查询指定边缘作业的子作业。不带该参数时, 查询所有非边缘作业和边缘父作业, 不包括边缘子作业 示例: 548483
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --show_detail
    optional    boolean    query    参数解释:  是否返回作业详情信息 示例: false
    约束限制:  无
    取值范围: true,false
    默认取值: false
  --status
    optional    string    query    参数解释:  作业状态 示例: job_submitting
    约束限制:  无
    取值范围: job_init（草稿） job_submitting（提交中） job_submit_fail（提交失败） job_running（运行中） job_running_exception（运行异常） job_downloading（下载中） job_idle（空闲） job_canceling（停止中） job_cancel_success（已停止） job_cancel_fail（停止失败） job_savepointing（保存点创建中） job_arrearage_stopped（因欠费被停止） job_arrearage_recovering（欠费作业恢复中） job_finish（已完成）
    默认取值: 无
  --sys_enterprise_project_name
    optional    string    query    参数解释:  企业项目名称 示例: DLI
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --tags
    optional    string    query    参数解释:  标签列表 示例: key_zy1=zy01,AA=aa
    约束限制:  符合键值对格式(如“key=value”)的字符串
    取值范围: 无
    默认取值: 无
  --user_name
    optional    string    query    参数解释:  用户名，可作为筛选条件 示例: ei_dlics_d00352431
    约束限制:  无
    取值范围: 无
    默认取值: 无
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ListFlinkJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListFlinkJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ListFlinkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    string    参数解释:  执行请求是否成功。“true”表示请求执行成功 示例: true
    约束限制:  无
    取值范围: true,false
    默认取值: 无
  job_list.jobs.[N].create_time
    integer    参数解释:  作业创建时间 示例: 1516952770835
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  job_list.jobs.[N].desc
    string    参数解释:  作业描述 示例: 作业描述
    约束限制:  长度在[0,2048]范围内的字符串
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].duration
    integer    参数解释:  作业运行时长，单位ms，当“show_detail”为“false”时独有 示例: 30000
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  job_list.jobs.[N].edge_group_ids.[N]
    array<string>    参数解释:  边缘计算组ID列表 示例: 62de1e1c-066e-48a8-a79d-f461a31b2ee1,2eb00f85-99f2-4144-bcb7-d39ff47f9002
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].entrypoint_args
    string    参数解释:  jar包作业运行参数，多个参数之间用空格分隔。show_detail为true时独有的 示例: custom.dir=/usr custom.prefix=dli
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].execution_graph
    string    参数解释:  作业执行计划，“show_detail”为“false”时独有
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].graph_editor_enabled
    boolean    参数解释:  作业的流图是否可编辑。“true”表示作业的流图可以编辑，“false”表示作业的流图不可以编辑 示例: false
    约束限制:  无
    取值范围: true,false
    默认取值: 无
  job_list.jobs.[N].has_savepoint
    boolean    参数解释:  作业是否有保存点。“true”表示作业有保存点，“false”表示作业没有保存点 示例: false
    约束限制:  无
    取值范围: true,false
    默认取值: 无
  job_list.jobs.[N].job_config.checkpoint_enabled
    boolean    参数解释:  是否开启作业自动快照功能 示例: false
    约束限制:  无
    取值范围: true,false
    默认取值: false
  job_list.jobs.[N].job_config.checkpoint_interval
    integer    参数解释:  快照时间间隔, 单位为秒 示例: 10
    约束限制:  无
    取值范围: 无
    默认取值: 10
  job_list.jobs.[N].job_config.checkpoint_mode
    string    参数解释:  快照模式 示例: exactly_once
    约束限制:  无
    取值范围: exactly_once（数据只被消费一次） at_least_once（数据至少被消费一次）
    默认取值: 无
  job_list.jobs.[N].job_config.checkpoint_path
    string    参数解释: 检查点保存路径 示例: obs://cwk/checkpoint/
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.config_url
    string    参数解释: 用户上传的config包OBS路径。 示例: obs://bucket-62099355b894428e8916573ae635f1f9/di-flink/lib/client.jks,obs://bucket-62099355b894428e8916573ae635f1f9/di-flink/lib/client.jks
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.cu_number
    integer    参数解释:  用户为作业选择的CU数量 示例: 2
    约束限制:  无
    取值范围: [2,400]
    默认取值: 2
  job_list.jobs.[N].job_config.dependency_files.[N]
    array<string>    参数解释:  用户已上传到DLI资源管理系统的资源包名，用户自定义作业的依赖文件 示例: ["zsdas/wordcount.jar","ygj/flink-dis-to-kafka-v5.jar"]
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.dependency_jars.[N]
    array<string>    参数解释:  用户已上传到DLI资源管理系统的资源包名，用户自定义作业的其他依赖包 示例: ["zsdas/wordcount.jar","ygj/flink-dis-to-kafka-v5.jar"]
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.dirty_data_strategy
    string    参数解释:  作业脏数据策略 示例: 0
    约束限制:  无
    取值范围: 0（忽略） 1（抛出异常） 2:obsDir（保存，obsDir表示脏数据存储路径）
    默认取值: 无
  job_list.jobs.[N].job_config.edge_group_ids.[N]
    array<string>    参数解释:  边缘计算组ID列表 示例: 62de1e1c-066e-48a8-a79d-f461a31b2ee1,2eb00f85-99f2-4144-bcb7-d39ff47f9002
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.entrypoint
    string    参数解释:  用户已上传到DLI资源管理系统的资源包名，用户自定义作业主类所在的jar包 示例: obs://test/demo/WindowJoin.jar
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.execution_agency_urn
    string    参数解释:  授权给DLI的委托名。Flink1.15版本时支持配置该参数。 示例: agency
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.executor_cu_number
    integer    参数解释:  计算节点cu数 示例: 0
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  job_list.jobs.[N].job_config.executor_number
    integer    参数解释:  作业使用计算节点个数 示例: 0
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  job_list.jobs.[N].job_config.feature
    string    参数解释: 自定义作业特性。表示用户作业使用的Flink镜像类型。basic：表示使用DLI提供的基础Flink镜像。custom：表示使用用户自定义的Flink镜像 示例: basic
    约束限制:  无
    取值范围: basic：表示使用DLI提供的基础Flink镜像 custom：表示使用用户自定义的Flink镜像
    默认取值: 无
  job_list.jobs.[N].job_config.flink_log_config
    string    Flink作业日志级别配置（JSON格式）。 支持全局root_logger_level及类/包级别loggers_level_of_class精细化控制，可选值为：TRACE，DEBUG，INFO，WARN，ERROR。 例如：{\"root_logger_level\":\"INFO\",\"loggers_level_of_class\":{\"org.apache.flink\":\"WARN\",\"org.apache.kafka.clients.consumer.KafkaConsumer\":\"DEBUG\",\"com.mycompany.job.MainFunction\":\"TRACE\"}}
  job_list.jobs.[N].job_config.flink_version
    string    参数解释: Flink版本。当用户设置“feature”为“basic”时，该参数生效。用户可通过与“feature”参数配合使用，指定作业运行使用的DLI基础Flink镜像的版本 示例: 1.17
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.graph_editor_data
    string    参数解释: 流图编辑数据
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.graph_editor_enabled
    boolean    参数解释: 流图编辑开关 示例: false
    约束限制:  无
    取值范围: 无
    默认取值: false
  job_list.jobs.[N].job_config.idle_state_retention
    integer    参数解释:  空闲状态过期周期 示例: 3600
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  job_list.jobs.[N].job_config.image
    string    参数解释: 自定义镜像。格式为：组织名/镜像名:镜像版本。当用户设置“feature”为“custom”时，该参数生效。用户可通过与“feature”参数配合使用，指定作业运行使用自定义的Flink镜像 示例: dli/spark:2.4.8
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.log_enabled
    boolean    参数解释:  是否启用日志存储 示例: false
    约束限制:  无
    取值范围: true,false
    默认取值: false
  job_list.jobs.[N].job_config.manager_cu_number
    integer    参数解释:  管理单元CU数 示例: 1
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  job_list.jobs.[N].job_config.obs_bucket
    string    参数解释:  OBS桶名 示例: obs-demo
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.operator_config
    string    参数解释: 各算子并行度参数，以json的形式展示各算子id和并行度 示例: '{"operator_list":[{"id":"0a448493b4782967b150582570326227","parallelism":1},{"id":"6d2677a0ecc3fd8df0b72ec675edf8f4","parallelism":1},{"id":"ea632d67b7d595e5b851708ae9ad79d6","parallelism":1},{"id":"ddb598ad156ed281023ba4eebbe487e3","parallelism":1},{"id":"bc764cd8ddf7a0cff126f51c16239658","parallelism":1}]}'
    约束限制:  符合Json格式的字符串
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.parallel_number
    integer    参数解释:  用户设置的作业并行数， “show_detail”为“true”时独有 示例: 1
    约束限制:  无
    取值范围: [1,2000]
    默认取值: 1
  job_list.jobs.[N].job_config.real_cu_number
    integer    参数解释: 实际使用的CU数 示例: 0
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 0
  job_list.jobs.[N].job_config.resource_config.jobmanager_resource_spec.cpu
    number    可以使用的CPU核数。
  job_list.jobs.[N].job_config.resource_config.jobmanager_resource_spec.memory
    string    可以使用的内存。
  job_list.jobs.[N].job_config.resource_config.max_slot
    integer    该参数用于设置单个TaskManager可以提供的并行任务数量。每个Task Slot可以并行执行一个任务。增加 Task Slots 可以提高 TaskManager 的并行处理能力，但也会增加资源消耗。Task Slots的数量与TaskManager的CPU数相关联，因为每个CPU可以提供一个Task Slot。单TM Slot默认值为1。最小并行数不能小于1。
  job_list.jobs.[N].job_config.resource_config.parallel_number
    integer    作业的并行数，指作业中各个算子的并行执行的子任务的数量，算子的子任务数就是其对应算子的并行度。默认值为“1”。
  job_list.jobs.[N].job_config.resource_config.taskmanager_resource_spec.cpu
    number    可以使用的CPU核数。
  job_list.jobs.[N].job_config.resource_config.taskmanager_resource_spec.memory
    string    可以使用的内存。
  job_list.jobs.[N].job_config.resource_config_version
    string    资源配置版本。可选值 "v1" ,"v2".默认为“v1”。
  job_list.jobs.[N].job_config.restart_when_exception
    boolean    参数解释:  是否开启异常重启功能 示例: false
    约束限制:  无
    取值范围: true,false
    默认取值: 无
  job_list.jobs.[N].job_config.resume_checkpoint
    boolean    参数解释:  异常自动重启时，是否从最新checkpoint恢复，默认false 示例: 0
    约束限制:  无
    取值范围: true,false
    默认取值: false
  job_list.jobs.[N].job_config.resume_max_num
    integer    参数解释: 异常重试最大次数。-1代表无限 示例: -1
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.root_id
    integer    参数解释:  父作业ID 示例: 11
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.runtime_config
    string    参数解释: Flink作业运行时自定义优化参数 示例: "[{\"key\":\"high-availability\",\"value\":\"org.apache.flink.kubernetes.highavailability.KubernetesHaServicesFactory\" },{ \"key\":\"kubernetes.jobmanager.replicas\",\"value\":\"2\" },{ \"key\":\"high-availability.storageDir\",\"value\":\"obs://fz-test/test\"}]"
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.smn_topic
    string    参数解释:  当作业异常时，向该SMN主题推送告警信息 示例: cs_job_exception
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.static_estimator_config
    string    参数解释: 静态流图资源预估参数，以json的形式展示 示例: '{"operator_list":[{"id":"0a448493b4782967b150582570326227","parallelism":1},{"id":"6d2677a0ecc3fd8df0b72ec675edf8f4","parallelism":1},{"id":"ea632d67b7d595e5b851708ae9ad79d6","parallelism":1},{"id":"ddb598ad156ed281023ba4eebbe487e3","parallelism":1},{"id":"bc764cd8ddf7a0cff126f51c16239658","parallelism":1}]}'
    约束限制:  符合Json格式的字符串
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_config.tm_cus
    integer    参数解释: 单TM所占CU数 示例: 1
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  job_list.jobs.[N].job_config.tm_slot_num
    integer    参数解释: 单TM Slot数 示例: 1
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  job_list.jobs.[N].job_config.udf_jar_url
    string    参数解释:  用户已上传到DLI资源管理系统的资源包名，用户sql作业的udf jar通过该参数传入 示例: obs://cs-append/jar/udf/flink-1.13-demo-1.0-udf.jar obs://onlyci-7/flink/udx.jar
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_id
    integer    参数解释:  作业ID 示例: 50320
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].job_type
    string    参数解释:  作业类型 示例: flink_jar_job
    约束限制:  无
    取值范围: flink_sql_job（flink sql作业） flink_opensource_sql_job（flink opensource sql作业） flink_sql_edge_job（flink sql边缘作业） flink_jar_job（flink自定义作业）
    默认取值: 无
  job_list.jobs.[N].main_class
    string    参数解释:  jar包主类，“show_detail”为“false”时独有 示例: org.apache.spark.examples.streaming.JavaQueueStream
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].name
    string    参数解释:  作业名称 示例: test
    约束限制:  长度在[0,57]范围内的字符串
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].project_id
    string    参数解释:  作业所属用户标识，“show_detail”为“true”时独有 示例: 48cc2c48765f481480c7db940d6409d1
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].queue_name
    string    参数解释:  队列名称 示例: flink_17_queue
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].restart_times
    integer    参数解释:  重启次数 示例: 0
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  job_list.jobs.[N].root_id
    integer    参数解释:  父作业ID，“show_detail”为“false”时独有 示例: -1
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].run_mode
    string    参数解释:  作业运行模式，show_detail为true时独有 示例: shared_cluster
    约束限制:  无
    取值范围: shared_cluster（共享） exclusive_cluster（独享） edge_node（边缘节点）
    默认取值: 无
  job_list.jobs.[N].savepoint_path
    string    参数解释:  保存点路径 示例: obs://cwk/savepoint/
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].sql_body
    string    参数解释:  Stream SQL语句，“show_detail”为“false”时独有 示例: select * from source_table
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].start_time
    integer    参数解释:  作业开始时间 示例: 1516952710740
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  job_list.jobs.[N].status
    string    参数解释:  作业状态 示例: job_running
    约束限制:  无
    取值范围: job_init（草稿） job_submitting（提交中） job_submit_fail（提交失败） job_running（运行中） job_running_exception（运行异常） job_downloading（下载中） job_idle（空闲） job_canceling（停止中） job_cancel_success（已停止） job_cancel_fail（停止失败） job_savepointing（保存点创建中） job_arrearage_stopped（因欠费被停止） job_arrearage_recovering（欠费作业恢复中） job_finish（已完成）
    默认取值: 无
  job_list.jobs.[N].status_desc
    string    参数解释:  用户名称 示例: 作业状态描述
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].update_time
    integer    参数解释:  作业更新时间，“show_detail”为“false”时独有 示例: 1516952770835
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  job_list.jobs.[N].user_id
    string    参数解释:  作业所属用户标识，“show_detail”为“true”时独有 示例: ac4eaa303639409c8ab099d55eb1538e
    约束限制:  无
    取值范围: 无
    默认取值: 无
  job_list.jobs.[N].user_name
    string    参数解释:  用户名称 示例: testuser
    约束限制:  长度在[1,128]范围内的字符串
    取值范围: 无
    默认取值: 无
  job_list.total_count
    integer    参数解释:  作业查询结果条数 示例: 1
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  message
    string    参数解释:  系统提示信息，执行成功时，信息可能为空 示例: success
    约束限制:  无
    取值范围: 无
    默认取值: 无
```

## 输出示例

### 成功响应示例（HTTP 200）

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
  "message": "作业列表查询成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.23001",
  "error_msg": "查询作业列表失败，使用了错误的offset参数请设置不小于0的offset参数获取作业列表"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
