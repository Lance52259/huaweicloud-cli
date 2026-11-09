# CreateFlinkSqlJob

通过POST方式，提交流式SQL作业，请求体为JSON格式。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/streaming/sql-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    作业名称。长度限制：0-57个字符。
  --checkpoint_enabled
    optional    boolean    body    是否开启作业自动快照功能。
    开启：true；
    关闭：false；
    默认：false。
  --checkpoint_interval
    optional    integer    body    快照时间间隔, 单位为秒。默认值为10。
  --checkpoint_mode
    optional    integer    body    快照模式：
    1表示ExactlyOnce：数据只被消费一次。
    2表示AtLeastOnce：数据至少被消费一次。
    默认值为1。
  --cu_number
    optional    integer    body    用户为作业选择的CU数量，默认值为2。
  --desc
    optional    string    body    作业描述。长度限制：0-2048个字符。
  --dirty_data_strategy
    optional    string    body    作业脏数据策略。
    “2”：保存；
    “1”：抛出异常；
    “0”：忽略；
    默认值为“0”。
  --edge_group_ids.[N]
    optional    array<string>    body    边缘计算组ID列表。
  --execution_agency_urn
    optional    string    body    授权给DLI的委托名。Flink1.15版本时支持配置该参数。
  --flink_log_config
    optional    string    body    Flink作业日志级别配置（JSON格式）。 支持全局root_logger_level及类/包级别loggers_level_of_class精细化控制，可选值为：TRACE，DEBUG，INFO，WARN，ERROR。 例如：{\"root_logger_level\":\"INFO\",\"loggers_level_of_class\":{\"org.apache.flink\":\"WARN\",\"org.apache.kafka.clients.consumer.KafkaConsumer\":\"DEBUG\",\"com.mycompany.job.MainFunction\":\"TRACE\"}}
  --flink_version
    optional    string    body    Flink版本。当前只支持1.10和1.12。
  --idle_state_retention
    optional    integer    body    空闲状态过期周期，单位为秒，默认值为3600。
  --job_type
    optional    string    body    作业类型：flink_sql_job、flink_opensource_sql_job。
    默认值：“flink_opensource_sql_job”。
     “run_mode”为“exclusive_cluster”时，作业类型须为“flink_sql_job”或“flink_opensource_sql_job”。
     “run_mode””为“shared_cluster”时作业类型必须为”flink_sql_job“。
  --log_enabled
    optional    boolean    body    是否开启作业的日志上传到用户的OBS功能。默认为false。
  --manager_cu_number
    optional    integer    body    用户为作业选择的管理单元（jobmanager）CU数量，默认值为“1”。
  --obs_bucket
    optional    string    body    当checkpoint_enabled==true时，该参数是用户授权保存快照的OBS路径。当log_enabled ==true时，该参数是用户授权保存作业日志的OBS路径。
  --parallel_number
    optional    integer    body    用户设置的作业并行数目。默认值为1。
  --queue_name
    optional    string    body    队列名称。长度限制：1-128个字符。
  --resource_config.jobmanager_resource_spec.cpu
    optional    number    body    可以使用的CPU核数。
  --resource_config.jobmanager_resource_spec.memory
    optional    string    body    可以使用的内存。
  --resource_config.max_slot
    optional    integer    body    该参数用于设置单个TaskManager可以提供的并行任务数量。每个Task Slot可以并行执行一个任务。增加 Task Slots 可以提高 TaskManager 的并行处理能力，但也会增加资源消耗。Task Slots的数量与TaskManager的CPU数相关联，因为每个CPU可以提供一个Task Slot。单TM Slot默认值为1。最小并行数不能小于1。
  --resource_config.parallel_number
    optional    integer    body    作业的并行数，指作业中各个算子的并行执行的子任务的数量，算子的子任务数就是其对应算子的并行度。默认值为“1”。
  --resource_config.taskmanager_resource_spec.cpu
    optional    number    body    可以使用的CPU核数。
  --resource_config.taskmanager_resource_spec.memory
    optional    string    body    可以使用的内存。
  --resource_config_version
    optional    string    body    资源配置版本。可选值 "v1" ,"v2".默认为“v1”。v2版本对比于v1模版不支持设置CU数量，支持直接设置Job Manager Memory和Task Manager Memory。v1：适用于Flink 1.12、Flink 1.13、Flink 1.15。v2：适用于Flink 1.13、Flink 1.15、Flink 1.17。优先推荐使用V2版本的参数设置。
  --restart_when_exception
    optional    boolean    body    是否开启作业异常自动重启。默认为false。
  --resume_checkpoint
    optional    boolean    body    异常重启是否从checkpoint恢复。
  --resume_max_num
    optional    integer    body    异常重试最大次数，单位：次/小时。取值范围：-1或大于0。默认值为“-1”，表示无限次数。
  --run_mode
    optional    string    body    作业运行模式：
    shared_cluster：共享。
    exclusive_cluster：独享。
    edge_node：边缘节点。
    默认值为：shared_cluster
  --runtime_config
    optional    string    body    Flink作业运行时自定义优化参数。
  --smn_topic
    optional    string    body    当作业异常时，向该SMN主题推送告警信息。
  --sql_body
    optional    string    body    Stream SQL语句。长度限制：1024*1024个字符。
  --tags.[N].key
    optional    string    body    参数解释:  键 示例: key
    约束限制:  长度大于等于1且小于等于128
    取值范围: 无
    默认取值: 无
  --tags.[N].value
    optional    string    body    参数解释:  值 示例: value
    约束限制:  长度大于等于1且小于等于255
    取值范围: 无
    默认取值: 无
  --template_id
    optional    integer    body    模板Id。
    
    如果template_id和sql_body都不为空，优先sql_body；如果template_id不空，sql_body为空，以template_id内容填充sql_body。
  --tm_cus
    optional    integer    body    每个taskmanager的CU数，默认值为“1”。
  --tm_slot_num
    optional    integer    body    每个taskmanager的slot数，默认值为“(parallel_number*tm_cus)/(cu_number-manager_cu_number)”
  --udf_jar_url
    optional    string    body    用户自定义UDF文件，在后续作业中可以调用插入Jar包中的自定义函数。
    UDF Jar包的管理方式：
    上传OBS管理UDF Jar包：提前将对应的Jar包上传至OBS桶中。并在此处选择对应的OBS路径。 上传DLI管理UDF Jar包：提前将对应的Jar包上传至OBS桶中，并在DLI管理控制台的“数据管理>程序包管理”中创建程序包。 Flink1.15版本不再支持DLI管理UDF Jar包。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI CreateFlinkSqlJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateFlinkSqlJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "checkpoint_enabled": false,
    "checkpoint_interval": 10,
    "checkpoint_mode": 1,
    "cu_number": 2,
    "desc": "ECS作业",
    "dirty_data_strategy": "“0”",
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
        "key": "key",
        "value": "value"
      }
    ],
    "template_id": 100000,
    "tm_cus": 0,
    "tm_slot_num": 0,
    "udf_jar_url": "obs://bucket_name/test.jar"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI CreateFlinkSqlJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    string    执行请求是否成功。“true”表示请求执行成功。
  job.job_id
    integer    作业Id。
  job.status_desc
    string    当前状态描述，包含异常状态原因及建议。
  job.status_name
    string    作业状态名称。
  message
    string    消息内容
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": "true",
  "job": {
    "job_id": 148,
    "status_desc": "",
    "status_name": "job_init"
  },
  "message": "创建作业成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.11032",
  "error_msg": "SMN主题不存在请用户选择一个可用SMN主题"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
