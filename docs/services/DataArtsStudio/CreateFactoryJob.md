# CreateFactoryJob

创建作业

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/factory/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --name
    required    string    body    作业名称，只能包含六种字符：英文字母、数字、中文、中划线、下划线和点号。作业名称不能重复。
  --nodes.[N].location.x
    required    string    body    节点在作业画布上的横轴位置
  --nodes.[N].location.y
    required    string    body    节点在作业画布上的纵轴位置
  --nodes.[N].name
    required    string    body    节点名称。只能包含六种字符：英文字母、数字、中文、中划线、下划线和点号。同一个作业中节点名称不能重复。
  --nodes.[N].type
    required    string    body    节点类型：
    - HiveSQL：执行Hive SQL脚本
    - SparkSQL：执行Spark SQL脚本
    - DWSSQL：执行DWS SQL脚本
    - DLISQL：执行DLI SQL脚本
    - RDSSQL：执行RDS SQL脚本
    - Shell：执行Shell脚本
    - Python：执行Python脚本
    - DISTransferTask：创建DIS转储任务
    - CDMJob：执行CDM作业
    - OBSManager：执行OBS相关操作
    - Dummy：虚拟节点
    - RESTAPI：执行Rest API调用
    - DLISpark：执行DLI Spark作业
    - SMN：执行SMN通知
    - MRSSpark：执行MRS Spark作业
    - MapReduce：执行MapReduce作业
    - MRSFlink：执行MRS服务的FLlink作业
    - MRSFlinkJob：执行MRS服务的FlinkJob作业
    - MRSHetuEngine: 执行MRS服务的HetuEngine作业
  --process_type
    required    string    body    作业类型:
     - REAL_TIME: 实时处理
     - BATCH: 批处理
  --schedule.type
    required    string    body    调度类型
    - EXECUTE_ONCE: 作业立即运行，只运行一次。
    - CRON: 作业按指定频率周期执行。
    - EVENT:  根据事件触发执行。
  --approvers.[N].approver_name
    optional    string    body    审批人名称
  --basic_config.custom_fields
    optional    object    body    用户自定义属性字段
  --basic_config.execute_user
    optional    string    body    作业执行用户，必须是已存在的用户名。
  --basic_config.instance_timeout
    optional    integer    body    实例超时时间，单位是分钟。
  --basic_config.owner
    optional    string    body    作业责任人
  --basic_config.priority
    optional    integer    body    执行优先级。
  --basic_config.task_priority
    optional    integer    body    作业优先级，取值范围[0, 2]，默认值是0。0代表高优先级，1代表中优先级，2代表低优先级。
  --create_user
    optional    string    body    创建用户
  --directory
    optional    string    body    目录路径
  --last_update_user
    optional    string    body    作业最后修改人
  --log_path
    optional    string    body    日志路径
  --nodes.[N].conditions.[N].expression
    optional    string    body    EL表达式，如果EL表达式的计算结果为true，则触发执行本节点。
  --nodes.[N].conditions.[N].pre_node_name
    optional    string    body    本节点依赖的前一个节点名称
  --nodes.[N].cron_trigger.depend_jobs.[N].depend_fail_policy
    optional    string    body    依赖作业任务执行失败处理策略:
    - FAIL：停止作业，设置作业为失败状态。
    - IGNORE：继续执行作业。
    - SUSPEND： 挂起作业。
  --nodes.[N].cron_trigger.depend_jobs.[N].depend_period
    optional    string    body    依赖周期：
    - SAME_PERIOD：依赖被依赖作业的同周期任务的执行结果。
    - PRE_PERIOD：依赖被依赖作业的前一周期任务的执行结果。
  --nodes.[N].cron_trigger.depend_jobs.[N].jobs.[N]
    optional    array<string>    body    依赖的作业名称。
  --nodes.[N].cron_trigger.depend_pre_period
    optional    boolean    body    是否依赖本作业上一个运行周期任务的执行结果
  --nodes.[N].cron_trigger.end_time
    optional    string    body    调度结束时间，采用ISO 8601时间表示方法，格式为yyyy-MM-dd'T'HH:mm:ssZ，例如2018-10-22T23:59:59+08表示的时间为2018年10月22日23时59分59秒，在正8区，即北京时区。如果结束时间不配置，作业会按照调度周期一直执行下去。
  --nodes.[N].cron_trigger.expression
    optional    string    body    Cron表达式，格式为"<秒> <分> <时> <天> <月> <星期>"
  --nodes.[N].cron_trigger.expression_time_zone
    optional    string    body    Cron表达式对应的时区信息，例如GMT+8。默认值：使用DataArts Studio服务端所在的时区。
  --nodes.[N].cron_trigger.period
    optional    string    body    用于描述运行的间隔时间，格式为时间+时间单位。需要与expression中的表达式对应
  --nodes.[N].cron_trigger.start_time
    optional    string    body    调度开始时间，采用ISO 8601时间表示方法，格式为yyyy-MM-dd'T'HH:mm:ssZ，例如2018-10-22T23:59:59+08表示的时间为2018年10月22日23时59分59秒，在正8区，即北京时区。
  --nodes.[N].event_trigger.channel
    optional    string    body    DIS通道名称。通过DIS管理控制台获取通道名称：登录管理控制台。单击“数据接入服务”，左侧列表选择“通道管理”。通道管理页面中列出了用户拥有的通道
  --nodes.[N].event_trigger.concurrent
    optional    integer    body    调度并发数
  --nodes.[N].event_trigger.event_type
    optional    string    body    事件类型。
    - KAFKA: 选择对应的连接名称与topic，当有新的kafka消息时将会触发作业运行一次
    - DIS: 当前只支持监听DIS通道的新上报数据事件，每上报一条数据，触发作业运行一次。
    - OBS: 选择要监听的OBS路径，如果该路径下有新增文件，则触发调度；新增的文件的路径名，可以通过变量Job.trigger.obsNewFiles引用。前提条件：该OBS路径已经配置DIS消息通知。
  --nodes.[N].event_trigger.fail_policy
    optional    string    body    执行失败处理策略。
    - SUSPEND: 挂起
    - IGNORE：忽略失败，读取下一事件
  --nodes.[N].event_trigger.read_policy
    optional    string    body    读取策略。
    - LAST: 从上次位置读取
    - NEW：从最新位置读取
  --nodes.[N].exec_time_out_retry
    optional    string    body    节点是否超时重试
  --nodes.[N].fail_policy
    optional    string    body    作业失败策略：
    - FAIL：终止当前作业执行计划
    - IGNORE：继续执行下一个节点
    - SUSPEND：挂起当前作业执行计划
    - FAIL_CHILD： 终止后续节点执行计划
  --nodes.[N].max_execution_time
    optional    integer    body    节点最大执行时间，如果节点在最大执行时间内还未执行完成，会把节点置为失败状态。单位：分钟。
  --nodes.[N].polling_interval
    optional    integer    body    轮询节点执行结果时间间隔。单位：秒。
  --nodes.[N].pre_node_names.[N]
    optional    array<string>    body    节点名称
  --nodes.[N].properties.[N].name
    optional    string    body    属性名称。
    1.SQL类 HiveSQL、SparkSQL、DWSSQL、DLISQL、RDSSQL：
      取值如下：
        scriptName，脚本名称
        database，数据库名称
        connectionName，连接名称
        scriptArgs，脚本参数，key、value形式，多个参数间用\n分隔，例如key1=value1\nkey2=value2
    2.Host类 Shell Python
      取值如下：
        scriptName，脚本名称
        connectionName，连接名称
        arguments，脚本参数，key、value形式，多个参数间用\n分隔，例如key1=value1\nkey2=value2
    3.CDMJob
      取值如下：
        clusterName，集群名称
        jobName，作业名称
    4.DISTransferTask
      取值如下：
        streamName，DIS通道名称
        destinationType，转储目标
        duplicatePolicy，转储任务重名处理策略
        configuration，转储配置
    5.OBSManager
      取值如下：
        action，动作类型
        path，OBS路径
    6.RESTAPI
      取值如下：
        url，URL地址
        method，HTTP方法
        headers, HTTP消息头，每个消息头的格式为<消息头名称>=<值>，多个消息头之间使用换行符分割。
        body, 消息体
    7.SMN
      取值如下：
        topic，SMN主题URN
        subject，消息标题，给邮箱订阅者发送邮件时作为邮件主题。
        messageType, 消息类型
        message, 发送的消息。
    8.MRSSpark、MapReduce
      取值如下：
        clusterName，集群名称
        jobName，作业名称
        resourcePath，自定义Jar包OBS资源路径
        parameters，  Jar包自定义参数；对于开发的自定义Jar包，可以在此处对参数进行输入替换
        input，输入路径
        output，输出路径
        programParameter，运行程序参数；允许多个key:value，多个参数要用竖线隔开。
    9.DLISpark
      取值如下：
        clusterName，集群名称
        jobName，作业名称
        resourceType，DLI作业运行资源类型
        sparkConfig，Spark作业运行参数
        jobClass，主类名称。当应用程序类型为“.jar”时，主类名称不能为空。
        jarArgs，主类入口参数
        resourcePath，JAR包资源路径
    10.MRSFlink
      取值如下：
        clusterName，集群名称
        jobName，作业名称
        flinkJobType，flink作业类型；FLink SQL作业或Flink JAR作业。
        flinkJobProcessType，flink作业处理模式；批处理模式或流处理模式。
        scriptName，脚本名称；Flink SQL关联的SQL脚本。
        resourcePath，JAR包资源路径
        input，输入路径
        output，输出路径
        programParameter，运行程序参数；允许多个key:value，多个参数要用竖线隔开。
    11.MRS HetuEngine
      取值如下：
        clusterName，集群名称
        jobName，作业名称
        statementOrScript，脚本类型；SQL语句或关联SQL脚本
        statement，自定义的SQL内容。
        scriptName，选择关联的SQL脚本。
        Data Warehouse，指定HetuEngine服务所需数据连接。
        Schema，使用HetuEngine服务所要访问的数据源schema名称。
        Database，使用HetuEngine服务所要访问的数据源database名称。
        Queue，使用HetuEngine服务所需资源队列名称。
  --nodes.[N].properties.[N].value
    optional    string    body    属性值
  --nodes.[N].retry_interval
    optional    integer    body    失败重试时间间隔。单位：秒。
  --nodes.[N].retry_times
    optional    integer    body    节点失败重试次数。0代表不重试。
  --owner
    optional    string    body    责任人
  --params.[N].name
    optional    string    body    参数名称，只能包含英文字母、数字、中划线和下划线。
  --params.[N].type
    optional    string    body    参数类型:
      - variable: 变量
      - constants: 常量
  --params.[N].value
    optional    string    body    参数值
  --priority
    optional    string    body    优先级
  --schedule.cron.depend_jobs.[N].depend_fail_policy
    optional    string    body    依赖作业任务执行失败处理策略:
    - FAIL：停止作业，设置作业为失败状态。
    - IGNORE：继续执行作业。
    - SUSPEND： 挂起作业。
  --schedule.cron.depend_jobs.[N].depend_period
    optional    string    body    依赖周期：
    - SAME_PERIOD：依赖被依赖作业的同周期任务的执行结果。
    - PRE_PERIOD：依赖被依赖作业的前一周期任务的执行结果。
  --schedule.cron.depend_jobs.[N].jobs.[N]
    optional    array<string>    body    依赖的作业名称。
  --schedule.cron.depend_pre_period
    optional    boolean    body    是否依赖本作业上一个运行周期任务的执行结果
  --schedule.cron.end_time
    optional    string    body    调度结束时间，采用ISO 8601时间表示方法，格式为yyyy-MM-dd'T'HH:mm:ssZ，例如2018-10-22T23:59:59+08表示的时间为2018年10月22日23时59分59秒，在正8区，即北京时区。如果结束时间不配置，作业会按照调度周期一直执行下去。
  --schedule.cron.expression
    optional    string    body    Cron表达式，格式为"<秒> <分> <时> <天> <月> <星期>"
  --schedule.cron.expression_time_zone
    optional    string    body    Cron表达式对应的时区信息，例如GMT+8。默认值：使用DataArts Studio服务端所在的时区。
  --schedule.cron.period
    optional    string    body    用于描述运行的间隔时间，格式为时间+时间单位。需要与expression中的表达式对应
  --schedule.cron.start_time
    optional    string    body    调度开始时间，采用ISO 8601时间表示方法，格式为yyyy-MM-dd'T'HH:mm:ssZ，例如2018-10-22T23:59:59+08表示的时间为2018年10月22日23时59分59秒，在正8区，即北京时区。
  --schedule.event.channel
    optional    string    body    DIS通道名称。通过DIS管理控制台获取通道名称：登录管理控制台。单击“数据接入服务”，左侧列表选择“通道管理”。通道管理页面中列出了用户拥有的通道
  --schedule.event.concurrent
    optional    integer    body    调度并发数
  --schedule.event.event_type
    optional    string    body    事件类型。
    - KAFKA: 选择对应的连接名称与topic，当有新的kafka消息时将会触发作业运行一次
    - DIS: 当前只支持监听DIS通道的新上报数据事件，每上报一条数据，触发作业运行一次。
    - OBS: 选择要监听的OBS路径，如果该路径下有新增文件，则触发调度；新增的文件的路径名，可以通过变量Job.trigger.obsNewFiles引用。前提条件：该OBS路径已经配置DIS消息通知。
  --schedule.event.fail_policy
    optional    string    body    执行失败处理策略。
    - SUSPEND: 挂起
    - IGNORE：忽略失败，读取下一事件
  --schedule.event.read_policy
    optional    string    body    读取策略。
    - LAST: 从上次位置读取
    - NEW：从最新位置读取
  --single_node_job_flag
    optional    boolean    body    是否选择单任务，默认为false
  --single_node_job_type
    optional    string    body    单任务类型
  --target_status
    optional    string    body    在开启审批开关后，需要填写该字段。表示创建作业的目标状态。
     - SAVED: 保存态，表示作业仅保存，无法调度运行，需要提交并审核通过后才能运行。
     - SUBMITTED: 提交态，表示作业保存后会自动提交，需要审核通过才能运行。
     - PRODUCTION: 生产态，表示作业跳过审批环节，创建后可以直接运行。注意：只有工作空间的管理员用户才能创建生产态的作业。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio CreateFactoryJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateFactoryJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "approvers": [
      {
        "approver_name": "string"
      }
    ],
    "basic_config": {
      "custom_fields": {},
      "execute_user": "string",
      "instance_timeout": 0,
      "owner": "string",
      "priority": 0,
      "task_priority": 0
    },
    "create_user": "string",
    "directory": "string",
    "last_update_user": "string",
    "log_path": "string",
    "name": "string",
    "nodes": [
      {
        "conditions": [
          {
            "expression": "string",
            "pre_node_name": "string"
          }
        ],
        "cron_trigger": {
          "depend_jobs": [
            {
              "depend_fail_policy": "FAIL",
              "depend_period": "SAME_PERIOD",
              "jobs": [
                {}
              ]
            }
          ],
          "depend_pre_period": true,
          "end_time": "string",
          "expression": "0 0 0-23/1 * * ?",
          "expression_time_zone": "GMT+8",
          "period": "1 hours",
          "start_time": "2022-10-22T23:59:59+08"
        },
        "event_trigger": {
          "channel": "string",
          "concurrent": 0,
          "event_type": "KAFKA",
          "fail_policy": "SUSPEND",
          "read_policy": "LAST"
        },
        "exec_time_out_retry": "string",
        "fail_policy": "FAIL",
        "location": {
          "x": "string",
          "y": "string"
        },
        "max_execution_time": 0,
        "name": "string",
        "polling_interval": 0,
        "pre_node_names": [
          {}
        ],
        "properties": [
          {
            "name": "string",
            "value": "string"
          }
        ],
        "retry_interval": 0,
        "retry_times": 0,
        "type": "HiveSQL"
      }
    ],
    "owner": "string",
    "params": [
      {
        "name": "string",
        "type": "variable",
        "value": "string"
      }
    ],
    "priority": "string",
    "process_type": "BATCH",
    "schedule": {
      "cron": {
        "depend_jobs": [
          {
            "depend_fail_policy": "FAIL",
            "depend_period": "SAME_PERIOD",
            "jobs": [
              {}
            ]
          }
        ],
        "depend_pre_period": true,
        "end_time": "string",
        "expression": "0 0 0-23/1 * * ?",
        "expression_time_zone": "GMT+8",
        "period": "1 hours",
        "start_time": "2022-10-22T23:59:59+08"
      },
      "event": {
        "channel": "string",
        "concurrent": 0,
        "event_type": "KAFKA",
        "fail_policy": "SUSPEND",
        "read_policy": "LAST"
      },
      "type": "EXECUTE_ONCE"
    },
    "single_node_job_flag": true,
    "single_node_job_type": "DliSQL",
    "target_status": "SAVED"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio CreateFactoryJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.0102",
  "error_msg": "The job name already exists."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
