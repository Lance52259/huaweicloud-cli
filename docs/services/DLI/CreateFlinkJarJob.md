# CreateFlinkJarJob

用户自定义作业目前支持jar格式，运行在独享集群中。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/streaming/flink-jobs`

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
    默认：false
  --checkpoint_interval
    optional    integer    body    快照间隔，单位为秒。
    默认：10
    取值范围：1-3600
  --checkpoint_mode
    optional    integer    body    快照模式。
    1：exactly_once（精确一次）
    2：at_least_once（至少一次）
    默认：1
  --checkpoint_path
    optional    string    body    用户Jar中checkpoint的储存地址，不同作业路径需要保持不同。
  --cu_number
    optional    integer    body    用户为作业选择的CU数量，默认值为2。
  --dependency_files.[N]
    optional    array<string>    body    用户自定义的依赖文件。 依赖文件的管理方式：
    上传OBS管理依赖文件：提前将对应的依赖文件上传至OBS桶中。并在此处选择对应的OBS路径。 上传DLI管理依赖文件：提前将对应的依赖文件上传至OBS桶中，并在DLI管理控制台的“数据管理>程序包管理”中创建程序。 Flink1.15版本不推荐DLI管理依赖文件，Flink1.15版本以上不再支持DLI管理依赖文件。
  --dependency_jars.[N]
    optional    array<string>    body    用户自定义的依赖程序包。依赖的相关程序包将会被放置到集群classpath下。 依赖程序包程序包的管理方式：
    上传OBS管理依赖程序包：提前将对应的Jar包上传至OBS桶中。并在此处选择对应的OBS路径。 上传DLI管理依赖程序包：提前将对应的Jar包上传至OBS桶中，并在DLI管理控制台的“数据管理>程序包管理”中创建程序包 Flink1.15版本不推荐DLI管理依赖程序包，Flink1.15版本以上不再支持DLI管理依赖程序包。
  --desc
    optional    string    body    作业描述。长度限制：0-512个字符。
  --entrypoint
    optional    string    body    选择Jar作业程序包。
    Jar包的管理方式：
    上传OBS管理程序包：提前将对应的Jar包上传至OBS桶中。并在此处选择对应的OBS路径。 上传DLI管理程序包：提前将对应的Jar包上传至OBS桶中，并在DLI管理控制台的“数据管理>程序包管理”中创建程序包。 Flink1.15版本不推荐DLI管理程序包，Flink1.15版本以上不再支持DLI管理程序包。
  --entrypoint_args
    optional    string    body    作业入口类参数，多个参数之间空格分隔。
  --execution_agency_urn
    optional    string    body    授权给DLI的委托名。Flink1.15版本时支持配置该参数。
  --feature
    optional    string    body    作业特性。表示用户作业使用的Flink镜像类型。basic：表示使用DLI提供的基础Flink镜像。custom：表示使用用户自定义的Flink镜像。
  --flink_log_config
    optional    string    body    Flink作业日志级别配置（JSON格式）。 支持全局root_logger_level及类/包级别loggers_level_of_class精细化控制，可选值为：TRACE，DEBUG，INFO，WARN，ERROR。 例如：{\"root_logger_level\":\"INFO\",\"loggers_level_of_class\":{\"org.apache.flink\":\"WARN\",\"org.apache.kafka.clients.consumer.KafkaConsumer\":\"DEBUG\",\"com.mycompany.job.MainFunction\":\"TRACE\"}}
  --flink_version
    optional    string    body    Flink版本。当用户设置“feature”为“basic”时，该参数生效。用户可通过与“feature”参数配合使用，指定作业运行使用的DLI基础Flink镜像的版本。
  --image
    optional    string    body    自定义镜像。格式为：组织名/镜像名:镜像版本。当用户设置“feature”为“custom”时，该参数生效。用户可通过与“feature”参数配合使用，指定作业运行使用自定义的Flink镜像。关于如何使用自定义镜像，请参考《数据湖探索用户指南》
  --log_enabled
    optional    boolean    body    是否开启作业日志。
    开启：true
    关闭：false
    默认：false
  --main_class
    optional    string    body    作业入口类。
  --manager_cu_number
    optional    integer    body    用户为作业选择的管理节点CU数量，对应为flink jobmanager数量，默认值为1。
  --obs_bucket
    optional    string    body    当“log_enabled”为“true”时, 用户授权保存作业日志的OBS桶名。
  --parallel_number
    optional    integer    body    用户为作业选择的并发量，默认值为1.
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
    optional    string    body    资源配置版本。可选值 "v1" ,"v2".默认为"v1"。
  --restart_when_exception
    optional    boolean    body    是否开启异常重启功能，默认值为“false”。
  --resume_checkpoint
    optional    boolean    body    异常重启是否从checkpoint恢复。
  --resume_max_num
    optional    integer    body    异常重试最大次数，单位：次/小时。取值范围：-1或大于0。默认值为“-1”，表示无限次数。
  --runtime_config
    optional    string    body    Flink作业运行时自定义优化参数。
  --smn_topic
    optional    string    body    当作业异常时，向该SMN主题推送告警信息。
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
  --tm_cus
    optional    integer    body    每个taskmanager的CU数，默认值为“1”。
  --tm_slot_num
    optional    integer    body    每个taskmanager的slot数，默认值为“(parallel_number*tm_cus)/(cu_number-manager_cu_number)”。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI CreateFlinkJarJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateFlinkJarJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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
    "desc": "作业描述。",
    "entrypoint": "obs://bucket_name//test.jar",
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
    "smn_topic": "告警信息",
    "tags": [
      {
        "key": "key",
        "value": "value"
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI CreateFlinkJarJob --cli-profile=profileName --cli-jsonInput=request.json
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
  "is_success": true,
  "job": {
    "job_id": 138,
    "status_desc": "正在运行",
    "status_name": "running"
  },
  "message": "新建flink作业成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.11016",
  "error_msg": "作业请求中传入的的obs_bucket是未授权给数据胡探索服务的OBS桶请授权该OBS桶给实时流计算服务"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
