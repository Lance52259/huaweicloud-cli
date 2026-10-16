# ListFunctionTriggers

获取指定函数的所有触发器设置。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/triggers/{{function_urn}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
```

## 请求示例

```bash
hcloud FunctionGraph ListFunctionTriggers --cli-profile=profileName --project_id=value --function_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].trigger_id
    string    触发器ID。
  [N].trigger_type_code
    string    触发器类型。
    
    - TIMER: "定时触发器。"
    - APIG: "APIG触发器。"
    - CTS: "云审计服务触发器。"
    - DDS: "文档数据库服务触发器。"
    - DMS: "分布式服务触发器。"
    - DIS: "数据接入服务触发器。"
    - LTS: "云日志服务触发器。"
    - OBS: "对象存储触发器。"
    - SMN: "消息通知服务触发器。"
    - KAFKA: "专享版消息通知服务触发器。"
  [N].trigger_status
    string    "触发器状态"
    
    - ACTIVE: 启用状态。
    - DISABLED: 禁用状态。
  [N].event_data.name
    string    触发器名称
  [N].event_data.schedule_type
    string    定时触发类型（TIMER触发器参数）。
    - Rate：指定固定频率（分钟、小时、天数）定期调用函数，单位为分钟时，输入值不能超过60；单位为小时时，输入值不能超过24；单位为天时，输入值不能超过30。
    - Cron：指定Cron表达式定期调用函数
  [N].event_data.schedule
    string    定时触发规则（TIMER触发器参数）。
    - 触发类型为Rate时对应定时规则
    - 触发类型为Cron时对应Cron表达式
  [N].event_data.user_event
    string    附加信息（TIMER触发器参数）。
    当Timer触发器触发函数执行时，执行事件（函数的event参数）为：
    {"version": "v1.0", 
     "time": "2018-06-01T08:30:00+08:00", 
     "trigger_type": "TIMER", 
     "trigger_name": "Timer_001", 
     "user_event": "您输入的附加信息"}
  [N].event_data.triggerid
    string    APIG触发器id。（APIG触发器参数）
  [N].event_data.type
    integer    API接口类型（APIG触发器参数）。
    - 1：公有API
    - 2：私有API
  [N].event_data.path
    string    APIG接口PATH路径（APIG触发器参数）。
  [N].event_data.protocol
    string    API的请求协议（APIG触发器参数）。
  [N].event_data.req_method
    string    API的请求方式（APIG触发器参数）。
  [N].event_data.group_id
    string    API所属的分组编号（APIG触发器参数）。
  [N].event_data.group_name
    string    API所属的分组名称（APIG触发器参数）。
  [N].event_data.match_mode
    string    API的匹配方式（APIG触发器参数）。
    - SWA：前缀匹配
    - NORMAL：正常匹配（绝对匹配）
  [N].event_data.env_name
    string    API的发布环境（APIG触发器参数）。
  [N].event_data.env_id
    string    API的发布环境id（APIG触发器参数）。
  [N].event_data.api_id
    string    API编号（APIG触发器参数）。
  [N].event_data.api_name
    string    API名称（APIG触发器参数）。
  [N].event_data.auth
    string    API的认证方式（APIG触发器参数）。
    - IAM：IAM认证，只允许IAM用户能访问，安全级别中等
    - APP：采用Appkey&Appsecret认证，安全级别高，推荐使用
    - NONE：无认证模式，所有用户均可访问，不推荐使用
  [N].event_data.invoke_url
    string    API调用地址（APIG触发器参数）。
  [N].event_data.func_info.function_urn
    string    函数的URN，详细解释见FunctionGraph函数模型的描述。
  [N].event_data.func_info.invocation_type
    string    调用函数执行方式。
    - sync：同步执行
    - async：异步执行
  [N].event_data.func_info.timeout
    integer    API网关请求函数服务的超时时间（毫秒）。APIG触发器此参数必填。
  [N].event_data.func_info.version
    string    函数版本信息。
  [N].event_data.sl_domain
    string    APIG系统默认分配的子域名（APIG触发器参数）。
  [N].event_data.backend_type
    string    API的后端类型（APIG触发器参数）。
  [N].event_data.instance_id
    string    实例id。DDS、KAFKA、RABBITMQ触发器此参数必填。
    - APIG触发器：apig实例id
    - DDS触发器：文档数据库实例id
    - KAFKA触发器：KAFKA实例id
    - RABBITMQ触发器：RABBITMQ实例id
  [N].event_data.roma_app_id
    string    API归属的集成应用编号。（APIG触发器参数）
  [N].event_data.operations.[N]
    array<string>    自定义操作（CTS触发器参数）。
    CTS云审计服务类型和操作订阅所需要的事件通知，当CTS云审计服务获取已订阅的操作记录后，通过CTS触发器将采集到的操作记录作为参数传递来调用FunctionGraph函数。
  [N].event_data.collection_name
    string    集合名称（DDS触发器参数）。
  [N].event_data.db_name
    string    文档数据库名称（DDS触发器参数）。
  [N].event_data.db_password
    string    文档数据库密码（DDS触发器参数）。
  [N].event_data.db_user
    string    文档数据库用户名（DDS触发器参数）。
  [N].event_data.instance_addrs.[N]
    array<string>    文档数据库实例地址（DDS触发器参数）。
  [N].event_data.mode
    string    文档数据库实例类型（DDS触发器参数）。
    - Sharding：集群实例
    - ReplicaSet：副本集实例
    - Single：单节点实例
  [N].event_data.batch_size
    integer    批处理大小，单次函数执行处理的最大数据量。DIS、DDS、KAFKA、RABBITMQ触发器此参数必填。
    - DDS触发器：批处理大小设置1-10,000的范围内
    - DIS触发器：批处理大小设置1-10,000的范围内
    - KAFKA触发器：批处理大小设置1-1,000的范围内
    - RABBITMQ触发器：批处理大小设置1-1,000的范围内
  [N].event_data.queue_id
    string    队列id（DMS触发器参数）。
  [N].event_data.consumer_group_id
    string    消费组id（DMS触发器参数）。
  [N].event_data.polling_interval
    integer    拉取周期。
  [N].event_data.stream_name
    string    通道名称（DIS触发器参数）。
  [N].event_data.sharditerator_type
    string    起始位置（DIS触发器参数）。
    - TRIM_HORIZON：从最早被存储至分区的有效记录开始读取。
    - LATEST：从分区中的最新记录开始读取，此设置可以保证总是读到分区中最新记录。
  [N].event_data.polling_unit
    string    拉取周期单位（DIS触发器参数）。
    - s：秒
    - ms：毫秒
  [N].event_data.max_fetch_bytes
    integer    最大提取字节数（DIS触发器参数）。
  [N].event_data.is_serial
    string    串行处理数据（DIS触发器参数），如果开启该选项，取一次数据处理完之后才会取下一次数据；否则只要拉取周期到了就会取数据进行处理。
  [N].event_data.log_group_id
    string    日志组id（LTS触发器参数）。
  [N].event_data.log_topic_id
    string    日志流id（LTS触发器参数）。
  [N].event_data.bucket
    string    桶名称（OBS触发器参数），用作事件源的OBS存储桶，不能和本用户已有桶重名；不能和其他用户已有的桶重名；创建成功后不支持修改。
  [N].event_data.prefix
    string    前缀（OBS触发器参数），输入一个可选性前缀来限制对以此关键字开头的对象的通知。
  [N].event_data.suffix
    string    后缀（OBS触发器参数），输入一个可选性后缀来限制对以此关键字结尾的对象的通知
  [N].event_data.events.[N]
    array<string>    触发事件（OBS触发器参数）。
    - ObjectCreated：表示所有创建对象的操作，包含Put、Post、Copy对象以及合并段
    - Put：使用Put方法上传对象
    - Post：使用Post方法上传对象
    - Copy：使用copy方法复制对象
    - CompleteMultipartUpload：表示合并分段任务
    - ObjectRemoved：表示删除对象
    - Delete：指定对象版本号删除对象
    - DeleteMarkerCreated：不指定对象版本号删除对象
  [N].event_data.topic_urn
    string    主题URN（SMN触发器参数）。
  [N].event_data.topic_ids.[N]
    array<string>    KAFKA主题id列表（KAFKA触发器参数）。
  [N].event_data.kafka_user
    string    KAFKA账户名（KAFKA触发器参数）。
  [N].event_data.kafka_password
    string    KAFKA账户密码（KAFKA触发器参数）。
  [N].event_data.kafka_connect_address
    string    KAFKA实例连接IP地址（KAFKA触发器参数）。
  [N].event_data.kafka_ssl_enable
    boolean    KAFKA连接是否开启安全认证（KAFKA触发器参数）。
  [N].event_data.access_password
    string    RABBITMQ账户密码（RABBITMQ触发器参数）。
  [N].event_data.access_user
    string    RABBITMQ账户名（RABBITMQ触发器参数）。
  [N].event_data.connect_address
    string    实例连接IP地址（RABBITMQ触发器参数）。
  [N].event_data.exchange_name
    string    交换机名称（RABBITMQ触发器参数）。
  [N].event_data.vhost
    string    虚拟机名称（RABBITMQ触发器参数）。
  [N].event_data.ssl_enable
    boolean    RABBITMQ连接是否开启安全认证（RABBITMQ触发器参数）。
  [N].event_data.Key_encode
    boolean    EG obs触发器是否对对象加密（EVENTGRID触发器参数）。
  [N].event_data.agency
    string    使用的代理（EVENTGRID触发器参数）。
  [N].event_data.channel_name
    string    通道名称（EVENTGRID触发器参数）。
  [N].event_data.channel_id
    string    通道id（EVENTGRID触发器参数）。
  [N].event_data.source_name
    string    事件源名称（EVENTGRID触发器参数）。
  [N].event_data.created_time
    string    创建时间（EVENTGRID触发器参数）。
  [N].event_data.status
    string    触发器状态（EVENTGRID触发器参数）。
  [N].event_data.trigger_name
    string    触发器名称（EVENTGRID触发器参数）。
  [N].event_data.event_types.[N]
    array<string>    事件类型（EVENTGRID触发器参数）。
  [N].last_updated_time
    string    最后更新时间。
  [N].created_time
    string    触发器创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "created_time": "2019-08-09T10:42:07+08:00",
    "event_data": {
      "api_id": "4a59f6a7263c4d1dab3f69c34f98d949",
      "api_name": "API_test_triggers",
      "auth": "IAM",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "func_info": {
        "function_urn": "urn:fss:xxxxx:46b6f338fc3445b8846c71dfb1fbxxxx:function:default:test_triggers",
        "invocation_type": "sync",
        "timeout": 5000,
        "version": "latest"
      },
      "group_id": "9205f83fe721481eb490870d380cf31d",
      "group_name": "APIGroup_2mbe",
      "invoke_url": "https://ed94ae9494ba4f70ac24224747202140.{apig_endpoint}/test_triggers",
      "match_mode": "SWA",
      "name": "API_test_triggers",
      "path": "/test_triggers",
      "protocol": "HTTPS",
      "req_method": "ANY",
      "triggerid": "1b3b264db3b849118d007884b9bc8a60",
      "type": 1
    },
    "last_updated_time": "2019-08-09T10:42:07+08:00",
    "trigger_id": "1b3b264db3b849118d007884b9bc8a60",
    "trigger_status": "ACTIVE",
    "trigger_type_code": "APIG"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
