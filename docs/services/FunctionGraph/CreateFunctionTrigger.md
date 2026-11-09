# CreateFunctionTrigger

创建触发器。

- 可以创建的触发器类型包括TIMER、APIG、CTS、DDS、DMS、DIS、LTS、OBS、SMN、KAFKA。
- DDS和KAFKA触发器创建时默认为DISABLED状态，其他触发器默认为ACTIVE状态。
- TIMER、DDS、DMS、KAFKA、LTS触发器支持禁用，其他触发器不支持。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/triggers/{{function_urn}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --trigger_type_code
    required    string    body    触发器类型。
    
    - TIMER: 定时触发器。
    - APIG: APIGW触发器。
    - CTS: 云审计触发器，需要先开通云审计服务。
    - DDS: 文档数据库触发器，需要开启函数vpc。
    - DMS: 分布式消息服务触发器，需要配置dms委托。
    - DIS: 数据接入服务触发器，需要配置dis委托。
    - LTS: 云审计日志服务触发器，需要配置lts委托。
    - OBS: 对象存储服务触发器。
    - KAFKA: 专享版本kafka触发器。
  --event_data.Key_encode
    optional    boolean    body    EG obs触发器是否对对象加密（EVENTGRID触发器参数）。
  --event_data.access_password
    optional    string    body    RABBITMQ账户密码（RABBITMQ触发器参数）。RABBITMQ触发器此参数必填。
  --event_data.access_user
    optional    string    body    RABBITMQ账户名（RABBITMQ触发器参数）。
  --event_data.agency
    optional    string    body    使用的代理（EVENTGRID触发器参数）。
  --event_data.auth
    optional    string    body    API的认证方式（APIG触发器参数）。APIG触发器此参数必填。
    - IAM：IAM认证，只允许IAM用户能访问，安全级别中等
    - APP：采用Appkey&Appsecret认证，安全级别高，推荐使用
    - NONE：无认证模式，所有用户均可访问，不推荐使用
  --event_data.backend_type
    optional    string    body    API的后端类型（APIG触发器参数）。
  --event_data.batch_size
    optional    integer    body    批处理大小，单次函数执行处理的最大数据量。DIS、DDS、KAFKA、RABBITMQ触发器此参数必填。
    - DDS触发器：批处理大小设置1-10,000的范围内
    - DIS触发器：批处理大小设置1-10,000的范围内
    - KAFKA触发器：批处理大小设置1-1,000的范围内
    - RABBITMQ触发器：批处理大小设置1-1,000的范围内
  --event_data.bucket
    optional    string    body    桶名称（OBS触发器参数），用作事件源的OBS存储桶，不能和本用户已有桶重名；不能和其他用户已有的桶重名；创建成功后不支持修改。OBS触发器此参数必填。
  --event_data.channel_id
    optional    string    body    通道id（EVENTGRID触发器参数）。
  --event_data.channel_name
    optional    string    body    通道名称（EVENTGRID触发器参数）。
  --event_data.collection_name
    optional    string    body    集合名称（DDS触发器参数）。DDS触发器此参数必填。
  --event_data.connect_address
    optional    string    body    实例连接IP地址（RABBITMQ触发器参数）。
  --event_data.consumer_group_id
    optional    string    body    消费组id（DMS触发器参数）。DMS触发器此参数必填。
  --event_data.created_time
    optional    string    body    创建时间（EVENTGRID触发器参数）。
  --event_data.db_name
    optional    string    body    文档数据库名称（DDS触发器参数）。DDS触发器此参数必填。
  --event_data.db_password
    optional    string    body    文档数据库密码（DDS触发器参数）。DDS触发器此参数必填。
  --event_data.env_id
    optional    string    body    API的发布环境id（APIG触发器参数）。APIG触发器此参数必填。
  --event_data.env_name
    optional    string    body    API的发布环境（APIG触发器参数）。APIG触发器此参数必填。
  --event_data.event_types.[N]
    optional    array<string>    body    事件类型（EVENTGRID触发器参数）。
  --event_data.events.[N]
    optional    array<string>    body    触发事件（OBS触发器参数）。OBS触发器此参数必填。
    - ObjectCreated：表示所有创建对象的操作，包含Put、Post、Copy对象以及合并段
    - Put：使用Put方法上传对象
    - Post：使用Post方法上传对象
    - Copy：使用copy方法复制对象
    - CompleteMultipartUpload：表示合并分段任务
    - ObjectRemoved：表示删除对象
    - Delete：指定对象版本号删除对象
    - DeleteMarkerCreated：不指定对象版本号删除对象
  --event_data.exchange_name
    optional    string    body    交换机名称（RABBITMQ触发器参数）。RABBITMQ触发器此参数必填。
  --event_data.func_info.function_urn
    optional    string    body    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --event_data.func_info.invocation_type
    optional    string    body    调用函数执行方式。
    - sync：同步执行
    - async：异步执行
  --event_data.func_info.timeout
    optional    integer    body    API网关请求函数服务的超时时间（毫秒）。APIG触发器此参数必填。
  --event_data.func_info.version
    optional    string    body    函数版本信息。
  --event_data.group_id
    optional    string    body    API所属的分组编号（APIG触发器参数）。APIG触发器此参数必填。
  --event_data.group_name
    optional    string    body    API所属的分组名称
  --event_data.instance_id
    optional    string    body    实例id。DDS、KAFKA、RABBITMQ触发器此参数必填。
    - APIG触发器：apig实例id
    - DDS触发器：文档数据库实例id
    - KAFKA触发器：KAFKA实例id
    - RABBITMQ触发器：RABBITMQ实例id
  --event_data.is_serial
    optional    string    body    串行处理数据（DIS触发器参数），如果开启该选项，取一次数据处理完之后才会取下一次数据；否则只要拉取周期到了就会取数据进行处理。DIS触发器此参数必填。
  --event_data.kafka_connect_address
    optional    string    body    KAFKA实例连接IP地址（KAFKA触发器参数）。
  --event_data.kafka_password
    optional    string    body    KAFKA账户密码（KAFKA触发器参数）。
  --event_data.kafka_ssl_enable
    optional    boolean    body    KAFKA连接是否开启安全认证（KAFKA触发器参数）。
  --event_data.kafka_user
    optional    string    body    KAFKA账户名（KAFKA触发器参数）。
  --event_data.log_group_id
    optional    string    body    日志组id（LTS触发器参数）。LTS触发器此参数必填。
  --event_data.log_topic_id
    optional    string    body    日志流id（LTS触发器参数）。LTS触发器此参数必填。
  --event_data.match_mode
    optional    string    body    API的匹配方式（APIG触发器参数）。APIG触发器此参数必填。
    - SWA：前缀匹配
    - NORMAL：正常匹配（绝对匹配）
  --event_data.max_fetch_bytes
    optional    integer    body    最大提取字节数（DIS触发器参数）。
  --event_data.name
    optional    string    body    - TIMER触发器：触发器名称
    - APIG触发器：API名称
    - CTS触发器：通知名称
    - OBS触发器：事件通知名称，默认值为触发器id
  --event_data.operations.[N]
    optional    array<string>    body    自定义操作（CTS触发器参数）。CTS触发器此参数必填。
    CTS云审计服务类型和操作订阅所需要的事件通知，当CTS云审计服务获取已订阅的操作记录后，通过CTS触发器将采集到的操作记录作为参数传递来调用FunctionGraph函数。
  --event_data.path
    optional    string    body    APIG接口PATH路径（APIG触发器参数）。APIG触发器此参数必填。
  --event_data.polling_interval
    optional    integer    body    拉取周期。DIS、DMS触发器此参数必填。
  --event_data.polling_unit
    optional    string    body    拉取周期单位（DIS触发器参数）。DIS触发器此参数必填。
    - s：秒
    - ms：毫秒
  --event_data.prefix
    optional    string    body    前缀（OBS触发器参数），输入一个可选性前缀来限制对以此关键字开头的对象的通知。
  --event_data.protocol
    optional    string    body    API的请求协议（APIG触发器参数）。APIG触发器此参数必填。
  --event_data.queue_id
    optional    string    body    队列id（DMS触发器参数）。DMS触发器此参数必填。
  --event_data.req_method
    optional    string    body    API的请求方式（APIG触发器参数）。APIG触发器此参数必填。
  --event_data.schedule
    optional    string    body    定时触发规则（TIMER触发器参数）。TIMER触发器此参数必填。
    - 触发类型为Rate时对应定时规则
    - 触发类型为Cron时对应Cron表达式
  --event_data.schedule_type
    optional    string    body    定时触发类型（TIMER触发器参数）。TIMER触发器此参数必填
    - Rate：指定固定频率（分钟、小时、天数）定期调用函数，单位为分钟时，输入值不能超过60；单位为小时时，输入值不能超过24；单位为天时，输入值不能超过30。
    - Cron：指定Cron表达式定期调用函数
  --event_data.sharditerator_type
    optional    string    body    起始位置（DIS触发器参数）。DIS触发器此参数必填。
    - TRIM_HORIZON：从最早被存储至分区的有效记录开始读取。
    - LATEST：从分区中的最新记录开始读取，此设置可以保证总是读到分区中最新记录。
  --event_data.sl_domain
    optional    string    body    APIG系统默认分配的子域名（APIG触发器参数）。
  --event_data.source_name
    optional    string    body    事件源名称（EVENTGRID触发器参数）。
  --event_data.ssl_enable
    optional    boolean    body    RABBITMQ连接是否开启安全认证（RABBITMQ触发器参数）。
  --event_data.status
    optional    string    body    触发器状态（EVENTGRID触发器参数）。
  --event_data.stream_name
    optional    string    body    通道名称（DIS触发器参数）。DIS触发器此参数必填。
  --event_data.suffix
    optional    string    body    后缀（OBS触发器参数），输入一个可选性后缀来限制对以此关键字结尾的对象的通知
  --event_data.topic_ids.[N]
    optional    array<string>    body    KAFKA主题id列表（KAFKA触发器参数）。KAFKA触发器此参数必填。
  --event_data.topic_urn
    optional    string    body    主题URN（SMN触发器参数）。SMN触发器此参数必填。
  --event_data.trigger_name
    optional    string    body    触发器名称（EVENTGRID触发器参数）。
  --event_data.type
    optional    integer    body    API接口类型（APIG触发器参数）。APIG触发器此参数必填。
    - 1：公有API
    - 2：私有API
  --event_data.user_event
    optional    string    body    附加信息（TIMER触发器参数）。
    当Timer触发器触发函数执行时，执行事件（函数的event参数）为：
    {"version": "v1.0", 
     "time": "2018-06-01T08:30:00+08:00", 
     "trigger_type": "TIMER", 
     "trigger_name": "Timer_001", 
     "user_event": "您输入的附加信息"}
  --event_data.vhost
    optional    string    body    虚拟机名称（RABBITMQ触发器参数）。
  --event_type_code
    optional    string    body    消息代码。
  --trigger_status
    optional    string    body    触发器状态，取值为ACTIVE,DISABLED。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FunctionGraph CreateFunctionTrigger --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph CreateFunctionTrigger --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "event_data": {
      "Key_encode": true,
      "access_password": "xxx",
      "access_user": "rabbitmq-user",
      "agency": "xxx",
      "auth": "IAM",
      "backend_type": "FUNCTION",
      "batch_size": 100,
      "bucket": "test-bucket",
      "channel_id": "string",
      "channel_name": "string",
      "collection_name": "collection1",
      "connect_address": "192.168.0.1",
      "consumer_group_id": "3kdb11xxxxxx",
      "created_time": "string",
      "db_name": "testdb",
      "db_password": "xxx",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "event_types": [
        {}
      ],
      "events": [
        {}
      ],
      "exchange_name": "exchange1",
      "func_info": {
        "function_urn": "urn:fss:xxxxx:46b6f338fc3445b8846c71dfb1fbxxxx:function:default:test2-0:latest",
        "invocation_type": "sync",
        "timeout": 5000,
        "version": "latest"
      },
      "group_id": "fa508db2d5654b8a91ff7axxxxxxxxxxx",
      "group_name": "default",
      "instance_id": "xxx",
      "is_serial": "true",
      "kafka_connect_address": "192.168.1.116,192.168.1.152,192.168.1.78",
      "kafka_password": "xxx",
      "kafka_ssl_enable": true,
      "kafka_user": "kafka-user",
      "log_group_id": "5079xxxx-49xx-4axx-81xx-ab3b9exxxxxx",
      "log_topic_id": "1437xxxx-7fxx-40xx-9exx-e614aaxxxxxx",
      "match_mode": "SWA",
      "max_fetch_bytes": 4194304,
      "name": "xxx",
      "operations": [
        {}
      ],
      "path": "/test-function",
      "polling_interval": 30,
      "polling_unit": "s",
      "prefix": "images/",
      "protocol": "HTTPS",
      "queue_id": "3kdb11xxxxxx",
      "req_method": "ANY",
      "schedule": "3m",
      "schedule_type": "Rate",
      "sharditerator_type": "TRIM_HORIZON",
      "sl_domain": "fa508db2d5654bxxx.apig.{region-id}.xxx.com",
      "source_name": "string",
      "ssl_enable": true,
      "status": "ACTIVE",
      "stream_name": "dis-0130",
      "suffix": "jpg",
      "topic_ids": [
        {}
      ],
      "topic_urn": "urn:smn:{region-id}:{project-id}:{topic-name}",
      "trigger_name": "string",
      "type": 1,
      "user_event": "user test event",
      "vhost": "host1"
    },
    "event_type_code": "MessageCreated",
    "trigger_status": "ACTIVE",
    "trigger_type_code": "TIMER"
  },
  "path": {
    "function_urn": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud FunctionGraph CreateFunctionTrigger --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  trigger_id
    string    触发器ID。
  trigger_type_code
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
  trigger_status
    string    "触发器状态"
    
    - ACTIVE: 启用状态。
    - DISABLED: 禁用状态。
  event_data.name
    string    触发器名称
  event_data.schedule_type
    string    定时触发类型（TIMER触发器参数）。
    - Rate：指定固定频率（分钟、小时、天数）定期调用函数，单位为分钟时，输入值不能超过60；单位为小时时，输入值不能超过24；单位为天时，输入值不能超过30。
    - Cron：指定Cron表达式定期调用函数
  event_data.schedule
    string    定时触发规则（TIMER触发器参数）。
    - 触发类型为Rate时对应定时规则
    - 触发类型为Cron时对应Cron表达式
  event_data.user_event
    string    附加信息（TIMER触发器参数）。
    当Timer触发器触发函数执行时，执行事件（函数的event参数）为：
    {"version": "v1.0", 
     "time": "2018-06-01T08:30:00+08:00", 
     "trigger_type": "TIMER", 
     "trigger_name": "Timer_001", 
     "user_event": "您输入的附加信息"}
  event_data.triggerid
    string    APIG触发器id。（APIG触发器参数）
  event_data.type
    integer    API接口类型（APIG触发器参数）。
    - 1：公有API
    - 2：私有API
  event_data.path
    string    APIG接口PATH路径（APIG触发器参数）。
  event_data.protocol
    string    API的请求协议（APIG触发器参数）。
  event_data.req_method
    string    API的请求方式（APIG触发器参数）。
  event_data.group_id
    string    API所属的分组编号（APIG触发器参数）。
  event_data.group_name
    string    API所属的分组名称（APIG触发器参数）。
  event_data.match_mode
    string    API的匹配方式（APIG触发器参数）。
    - SWA：前缀匹配
    - NORMAL：正常匹配（绝对匹配）
  event_data.env_name
    string    API的发布环境（APIG触发器参数）。
  event_data.env_id
    string    API的发布环境id（APIG触发器参数）。
  event_data.api_id
    string    API编号（APIG触发器参数）。
  event_data.api_name
    string    API名称（APIG触发器参数）。
  event_data.auth
    string    API的认证方式（APIG触发器参数）。
    - IAM：IAM认证，只允许IAM用户能访问，安全级别中等
    - APP：采用Appkey&Appsecret认证，安全级别高，推荐使用
    - NONE：无认证模式，所有用户均可访问，不推荐使用
  event_data.invoke_url
    string    API调用地址（APIG触发器参数）。
  event_data.func_info.function_urn
    string    函数的URN，详细解释见FunctionGraph函数模型的描述。
  event_data.func_info.invocation_type
    string    调用函数执行方式。
    - sync：同步执行
    - async：异步执行
  event_data.func_info.timeout
    integer    API网关请求函数服务的超时时间（毫秒）。APIG触发器此参数必填。
  event_data.func_info.version
    string    函数版本信息。
  event_data.sl_domain
    string    APIG系统默认分配的子域名（APIG触发器参数）。
  event_data.backend_type
    string    API的后端类型（APIG触发器参数）。
  event_data.instance_id
    string    实例id。DDS、KAFKA、RABBITMQ触发器此参数必填。
    - APIG触发器：apig实例id
    - DDS触发器：文档数据库实例id
    - KAFKA触发器：KAFKA实例id
    - RABBITMQ触发器：RABBITMQ实例id
  event_data.roma_app_id
    string    API归属的集成应用编号。（APIG触发器参数）
  event_data.operations.[N]
    array<string>    自定义操作（CTS触发器参数）。
    CTS云审计服务类型和操作订阅所需要的事件通知，当CTS云审计服务获取已订阅的操作记录后，通过CTS触发器将采集到的操作记录作为参数传递来调用FunctionGraph函数。
  event_data.collection_name
    string    集合名称（DDS触发器参数）。
  event_data.db_name
    string    文档数据库名称（DDS触发器参数）。
  event_data.db_password
    string    文档数据库密码（DDS触发器参数）。
  event_data.db_user
    string    文档数据库用户名（DDS触发器参数）。
  event_data.instance_addrs.[N]
    array<string>    文档数据库实例地址（DDS触发器参数）。
  event_data.mode
    string    文档数据库实例类型（DDS触发器参数）。
    - Sharding：集群实例
    - ReplicaSet：副本集实例
    - Single：单节点实例
  event_data.batch_size
    integer    批处理大小，单次函数执行处理的最大数据量。DIS、DDS、KAFKA、RABBITMQ触发器此参数必填。
    - DDS触发器：批处理大小设置1-10,000的范围内
    - DIS触发器：批处理大小设置1-10,000的范围内
    - KAFKA触发器：批处理大小设置1-1,000的范围内
    - RABBITMQ触发器：批处理大小设置1-1,000的范围内
  event_data.queue_id
    string    队列id（DMS触发器参数）。
  event_data.consumer_group_id
    string    消费组id（DMS触发器参数）。
  event_data.polling_interval
    integer    拉取周期。
  event_data.stream_name
    string    通道名称（DIS触发器参数）。
  event_data.sharditerator_type
    string    起始位置（DIS触发器参数）。
    - TRIM_HORIZON：从最早被存储至分区的有效记录开始读取。
    - LATEST：从分区中的最新记录开始读取，此设置可以保证总是读到分区中最新记录。
  event_data.polling_unit
    string    拉取周期单位（DIS触发器参数）。
    - s：秒
    - ms：毫秒
  event_data.max_fetch_bytes
    integer    最大提取字节数（DIS触发器参数）。
  event_data.is_serial
    string    串行处理数据（DIS触发器参数），如果开启该选项，取一次数据处理完之后才会取下一次数据；否则只要拉取周期到了就会取数据进行处理。
  event_data.log_group_id
    string    日志组id（LTS触发器参数）。
  event_data.log_topic_id
    string    日志流id（LTS触发器参数）。
  event_data.bucket
    string    桶名称（OBS触发器参数），用作事件源的OBS存储桶，不能和本用户已有桶重名；不能和其他用户已有的桶重名；创建成功后不支持修改。
  event_data.prefix
    string    前缀（OBS触发器参数），输入一个可选性前缀来限制对以此关键字开头的对象的通知。
  event_data.suffix
    string    后缀（OBS触发器参数），输入一个可选性后缀来限制对以此关键字结尾的对象的通知
  event_data.events.[N]
    array<string>    触发事件（OBS触发器参数）。
    - ObjectCreated：表示所有创建对象的操作，包含Put、Post、Copy对象以及合并段
    - Put：使用Put方法上传对象
    - Post：使用Post方法上传对象
    - Copy：使用copy方法复制对象
    - CompleteMultipartUpload：表示合并分段任务
    - ObjectRemoved：表示删除对象
    - Delete：指定对象版本号删除对象
    - DeleteMarkerCreated：不指定对象版本号删除对象
  event_data.topic_urn
    string    主题URN（SMN触发器参数）。
  event_data.topic_ids.[N]
    array<string>    KAFKA主题id列表（KAFKA触发器参数）。
  event_data.kafka_user
    string    KAFKA账户名（KAFKA触发器参数）。
  event_data.kafka_password
    string    KAFKA账户密码（KAFKA触发器参数）。
  event_data.kafka_connect_address
    string    KAFKA实例连接IP地址（KAFKA触发器参数）。
  event_data.kafka_ssl_enable
    boolean    KAFKA连接是否开启安全认证（KAFKA触发器参数）。
  event_data.access_password
    string    RABBITMQ账户密码（RABBITMQ触发器参数）。
  event_data.access_user
    string    RABBITMQ账户名（RABBITMQ触发器参数）。
  event_data.connect_address
    string    实例连接IP地址（RABBITMQ触发器参数）。
  event_data.exchange_name
    string    交换机名称（RABBITMQ触发器参数）。
  event_data.vhost
    string    虚拟机名称（RABBITMQ触发器参数）。
  event_data.ssl_enable
    boolean    RABBITMQ连接是否开启安全认证（RABBITMQ触发器参数）。
  event_data.Key_encode
    boolean    EG obs触发器是否对对象加密（EVENTGRID触发器参数）。
  event_data.agency
    string    使用的代理（EVENTGRID触发器参数）。
  event_data.channel_name
    string    通道名称（EVENTGRID触发器参数）。
  event_data.channel_id
    string    通道id（EVENTGRID触发器参数）。
  event_data.source_name
    string    事件源名称（EVENTGRID触发器参数）。
  event_data.created_time
    string    创建时间（EVENTGRID触发器参数）。
  event_data.status
    string    触发器状态（EVENTGRID触发器参数）。
  event_data.trigger_name
    string    触发器名称（EVENTGRID触发器参数）。
  event_data.event_types.[N]
    array<string>    事件类型（EVENTGRID触发器参数）。
  last_updated_time
    string    最后更新时间。
  created_time
    string    触发器创建时间。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_time": "2019-10-29T17:15:53+08:00",
  "event_data": {
    "name": "Timer-cpg3",
    "schedule": "3m",
    "schedule_type": "Rate"
  },
  "last_updated_time": "2019-10-29T17:15:53+08:00",
  "trigger_id": "9a14fae1-78cf-4185-ac7a-429eb6dc41fb",
  "trigger_status": "ACTIVE",
  "trigger_type_code": "TIMER"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
