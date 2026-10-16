# UpdateEventStreaming

更新事件流。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/eventstreamings/{{eventstreaming_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eventstreaming_id
    required    string    path    事件流ID
  --name
    required    string    body    事件流名称，租户下唯一，由字母、数字、点、下划线和中划线组成，必须字母或数字开头
  --description
    optional    string    body    事件流描述
  --option.batch_window.count
    optional    integer    body    批量推送条数[1,10000]
  --option.batch_window.interval
    optional    integer    body    批量推送间隔[0,15]，单位秒
  --option.batch_window.time
    optional    integer    body    重试次数
  --option.thread_num
    optional    integer    body    并发数
  --rule_config.filter
    optional    object    body    过滤规则
  --rule_config.transform.template
    optional    string    body    变量类型规则时，规则内容的模板定义，支持对已定义变量的引用。
  --rule_config.transform.type
    optional    string    body    转换规则类型
  --rule_config.transform.value
    optional    string    body    常量类型规则时，字段为常量内容定义；
    变量类型规则时，为变量定义，内容必须为JsonObject字符串。
    变量最多支持100个，且不支持嵌套结构定义；
    变量名由字母、数字、点、下划线和中划线组成，必须字母或数字开头不能以HC.开头，长度不超过64个字符；
    变量值表达式支持常量或JsonPath表达式，字符串长度不超过1024个字符。
  --sink.name
    optional    string    body    事件目标类型名称
  --sink.sink_fg.agency
    optional    string    body    租户委托
  --sink.sink_fg.invoke_type
    optional    string    body    函数执行方式,同步/异步
  --sink.sink_fg.urn
    optional    string    body    函数链接
  --sink.sink_kafka.connectionId
    optional    string    body    目标连接id
  --sink.sink_kafka.keyTransform.[N].template
    optional    string    body    变量类型规则时，规则内容的模板定义，支持对已定义变量的引用。
  --sink.sink_kafka.keyTransform.[N].type
    optional    string    body    转换规则类型
  --sink.sink_kafka.keyTransform.[N].value
    optional    string    body    常量类型规则时，字段为常量内容定义；
    变量类型规则时，为变量定义，内容必须为JsonObject字符串。
    变量最多支持100个，且不支持嵌套结构定义；
    变量名由字母、数字、点、下划线和中划线组成，必须字母或数字开头不能以HC.开头，长度不超过64个字符；
    变量值表达式支持常量或JsonPath表达式，字符串长度不超过1024个字符。
  --sink.sink_kafka.topic
    optional    string    body    topic名称
  --sink.sink_obs.access_key
    optional    string    body    AK
  --sink.sink_obs.obs_bucket
    optional    string    body    桶
  --sink.sink_obs.obs_path
    optional    string    body    转储目录
  --sink.sink_obs.secret_key
    optional    string    body    SK
  --sink.sink_obs.time_format
    optional    string    body    时间目录格式
  --source.name
    optional    string    body    事件源类型名称
  --source.source_community_rocketmq.access_key
    optional    string    body    用户名
  --source.source_community_rocketmq.addr
    optional    string    body    rockectMq连接地址
  --source.source_community_rocketmq.consume_timeout
    optional    integer    body    消费超时时间
  --source.source_community_rocketmq.consumer_batch_max_size
    optional    integer    body    批量消费最大消息数
  --source.source_community_rocketmq.consumer_thread_nums
    optional    integer    body    线程消费数
  --source.source_community_rocketmq.enable_acl
    optional    boolean    body    ACL访问控制
  --source.source_community_rocketmq.group
    optional    string    body    消费组
  --source.source_community_rocketmq.instance_id
    optional    string    body    实例ID，仅dms的rockectMq需要该字段
  --source.source_community_rocketmq.instance_name
    optional    string    body    实例名称，仅dms的rockectMq需要该字段
  --source.source_community_rocketmq.max_reconsume_times
    optional    integer    body    最大重试次数，-1表示一直重试
  --source.source_community_rocketmq.message_type
    optional    string    body    消息类型
  --source.source_community_rocketmq.secret_key
    optional    string    body    密码
  --source.source_community_rocketmq.ssl_enable
    optional    boolean    body    开启SSL
  --source.source_community_rocketmq.subnet_id
    optional    string    body    子网id
  --source.source_community_rocketmq.suspend_current_queue_time_millis
    optional    integer    body    重试间隔，单位ms
  --source.source_community_rocketmq.tag
    optional    string    body    标签
  --source.source_community_rocketmq.topic
    optional    string    body    topic名称
  --source.source_community_rocketmq.vpc_id
    optional    string    body    虚拟云id
  --source.source_dms_rocketmq.access_key
    optional    string    body    用户名
  --source.source_dms_rocketmq.consume_timeout
    optional    integer    body    消费超时时间
  --source.source_dms_rocketmq.consumer_batch_max_size
    optional    integer    body    批量消费最大消息数
  --source.source_dms_rocketmq.consumer_thread_nums
    optional    integer    body    线程消费数
  --source.source_dms_rocketmq.enable_acl
    optional    boolean    body    ACL访问控制
  --source.source_dms_rocketmq.engine_version
    optional    string    body    mq实例版本
  --source.source_dms_rocketmq.group
    optional    string    body    消费组
  --source.source_dms_rocketmq.instance_id
    optional    string    body    实例ID，仅dms的rockectMq需要该字段
  --source.source_dms_rocketmq.instance_name
    optional    string    body    实例名称，仅dms的rockectMq需要该字段
  --source.source_dms_rocketmq.max_reconsume_times
    optional    integer    body    最大重试次数，-1表示一直重试
  --source.source_dms_rocketmq.message_type
    optional    string    body    消费方式，针对不同生产顺序消息类型，选择消费方式会导致不同结果，请严格按照需求选择消费方式。1、生产顺序为：设置消息组，保证消息顺序发送。消费方式为：顺序消费，实际消息处理结果：按照消息组粒度，严格保证消息顺序。 同一消息组内的消息的消费顺序和发送顺序完全一致。2、生产顺序为：设置消息组，保证消息顺序发送。消费方式为：并发消费，实际消息处理结果：并发消费，尽可能按时间顺序处理。3、生产顺序为：未设置消息组，消息乱序发送。消费方式为：顺序消费，实际消息处理结果：按队列存储粒度，严格顺序。 基于 Apache RocketMQ 本身队列的属性，消费顺序和队列存储的顺序一致，但不保证和发送顺序一致。4、生产顺序为：未设置消息组，消息乱序发送。消费方式为：并发消费，实际消息处理结果：并发消费，尽可能按照时间顺序处理。
  --source.source_dms_rocketmq.secret_key
    optional    string    body    密码
  --source.source_dms_rocketmq.ssl_enable
    optional    boolean    body    开启SSL
  --source.source_dms_rocketmq.suspend_current_queue_time_millis
    optional    integer    body    重试间隔，单位ms
  --source.source_dms_rocketmq.tag
    optional    string    body    标签
  --source.source_dms_rocketmq.topic
    optional    string    body    topic名称
  --source.source_kafka.addr
    optional    string    body    kafka连接地址
  --source.source_kafka.enable_sasl_ssl
    optional    boolean    body    SASL_SSL是否开启
  --source.source_kafka.group
    optional    string    body    kafka消费组
  --source.source_kafka.instance_id
    optional    string    body    kafka实例ID
  --source.source_kafka.instance_name
    optional    string    body    kafka实例名称
  --source.source_kafka.password
    optional    string    body    用户密码
  --source.source_kafka.sasl_mechanism
    optional    string    body    SASL认证机制
  --source.source_kafka.security_protocol
    optional    string    body    安全协议
  --source.source_kafka.seek_to
    optional    string    body    消费点位
  --source.source_kafka.ssl_certificate_pwd
    optional    string    body    SASL证书密码
  --source.source_kafka.ssl_certificate_url
    optional    string    body    SASL证书地址，配置的obs地址
  --source.source_kafka.topic
    optional    string    body    kafka topic名称
  --source.source_kafka.user_name
    optional    string    body    用户名
  --source.source_mobile_rocketmq.access_key
    optional    string    body    AccessKey
  --source.source_mobile_rocketmq.addr
    optional    string    body    地址
  --source.source_mobile_rocketmq.addr_type
    optional    string    body    接入点类型
  --source.source_mobile_rocketmq.authentication_required
    optional    boolean    body    鉴权认证
  --source.source_mobile_rocketmq.consume_timeout
    optional    integer    body    消费超时时间
  --source.source_mobile_rocketmq.consumer_batch_max_size
    optional    integer    body    批量消费最大消息数
  --source.source_mobile_rocketmq.consumer_max_wait
    optional    integer    body    批量消费最大等待时长，单位：秒
  --source.source_mobile_rocketmq.consumer_thread_nums
    optional    integer    body    消费线程数
  --source.source_mobile_rocketmq.group_id
    optional    string    body    消费组id
  --source.source_mobile_rocketmq.instance_id
    optional    string    body    实例id
  --source.source_mobile_rocketmq.max_reconsumer_times
    optional    integer    body    最大重试次数
  --source.source_mobile_rocketmq.message_model
    optional    string    body    订阅方式
  --source.source_mobile_rocketmq.message_type
    optional    string    body    消息类型
  --source.source_mobile_rocketmq.msg_trace_switch
    optional    boolean    body    保存消息轨迹
  --source.source_mobile_rocketmq.sdk_url
    optional    string    body    依赖SDK
  --source.source_mobile_rocketmq.secret_key
    optional    string    body    SecretKey
  --source.source_mobile_rocketmq.subnet_id
    optional    string    body    子网
  --source.source_mobile_rocketmq.suspend_time
    optional    integer    body    失败重试的等待时间
  --source.source_mobile_rocketmq.tag
    optional    string    body    标签
  --source.source_mobile_rocketmq.topic
    optional    string    body    topic
  --source.source_mobile_rocketmq.vpc_id
    optional    string    body    虚拟私有云
```

## 请求示例

1. 执行 `hcloud EG UpdateEventStreaming --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG UpdateEventStreaming --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "option": {
      "batch_window": {
        "count": 1,
        "interval": 1,
        "time": 1
      },
      "thread_num": 1
    },
    "rule_config": {
      "filter": "value",
      "transform": {
        "template": "value",
        "type": "value",
        "value": "value"
      }
    },
    "sink": {
      "name": "value",
      "sink_fg": {
        "agency": "value",
        "invoke_type": "value",
        "urn": "value"
      },
      "sink_kafka": {
        "connectionId": "value",
        "keyTransform": [
          {
            "template": "value",
            "type": "value",
            "value": "value"
          }
        ],
        "topic": "value"
      },
      "sink_obs": {
        "access_key": "value",
        "obs_bucket": "value",
        "obs_path": "value",
        "secret_key": "value",
        "time_format": "value"
      }
    },
    "source": {
      "name": "value",
      "source_community_rocketmq": {
        "access_key": "value",
        "addr": "value",
        "consume_timeout": 1,
        "consumer_batch_max_size": 1,
        "consumer_thread_nums": 1,
        "enable_acl": true,
        "group": "value",
        "instance_id": "value",
        "instance_name": "value",
        "max_reconsume_times": 1,
        "message_type": "value",
        "secret_key": "value",
        "ssl_enable": true,
        "subnet_id": "value",
        "suspend_current_queue_time_millis": 1,
        "tag": "value",
        "topic": "value",
        "vpc_id": "value"
      },
      "source_dms_rocketmq": {
        "access_key": "value",
        "consume_timeout": 1,
        "consumer_batch_max_size": 1,
        "consumer_thread_nums": 1,
        "enable_acl": true,
        "engine_version": "value",
        "group": "value",
        "instance_id": "value",
        "instance_name": "value",
        "max_reconsume_times": 1,
        "message_type": "value",
        "secret_key": "value",
        "ssl_enable": true,
        "suspend_current_queue_time_millis": 1,
        "tag": "value",
        "topic": "value"
      },
      "source_kafka": {
        "addr": "value",
        "enable_sasl_ssl": true,
        "group": "value",
        "instance_id": "value",
        "instance_name": "value",
        "password": "value",
        "sasl_mechanism": "value",
        "security_protocol": "value",
        "seek_to": "value",
        "ssl_certificate_pwd": "value",
        "ssl_certificate_url": "value",
        "topic": "value",
        "user_name": "value"
      },
      "source_mobile_rocketmq": {
        "access_key": "value",
        "addr": "value",
        "addr_type": "value",
        "authentication_required": true,
        "consume_timeout": 1,
        "consumer_batch_max_size": 1,
        "consumer_max_wait": 1,
        "consumer_thread_nums": 1,
        "group_id": "value",
        "instance_id": "value",
        "max_reconsumer_times": 1,
        "message_model": "value",
        "message_type": "value",
        "msg_trace_switch": true,
        "sdk_url": "value",
        "secret_key": "value",
        "subnet_id": "value",
        "suspend_time": 1,
        "tag": "value",
        "topic": "value",
        "vpc_id": "value"
      }
    }
  },
  "path": {
    "eventstreaming_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud EG UpdateEventStreaming --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  eventStreamingID
    string    事件流ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "eventStreamingID": "23709d68-54d5-423b-a6be-03302e893152"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
