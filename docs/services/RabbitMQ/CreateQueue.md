# CreateQueue

创建Queue。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`PUT /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/queues`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --vhost
    required    string    path    vhost名称，名称中包含/时，需要将/替换为__F_SLASH__，否则会调用失败。例如：Vhost名称为/test，入参值为__F_SLASH__test。
  --auto_delete
    required    boolean    body    是否自动删除
  --name
    required    string    body    Queue名称
  --dead_letter_exchange
    optional    string    body    死信Exchange名称，消息被拒绝或过期时将重新发布到该Exchange。
  --dead_letter_routing_key
    optional    string    body    死信Exchange的RoutingKey，死信Exchange会发送死信消息到绑定对应RoutingKey的Queue上。
  --durable
    optional    boolean    body    是否持久化[（AMQP版本默认持久化，不涉及此字段）](tag:hws,hws_hk,hws_eu,srg)
  --lazy_mode
    optional    string    body    若设置惰性队列，请输入lazy。惰性队列模式会在磁盘上存储尽可能多的消息以减少内存使用；若不设置，队列将消息存储在内存缓存以尽可能快地传递消息。[（AMQP版本默认将消息存储到磁盘，不涉及此字段）](tag:hws,hws_hk,hws_eu,srg)
  --message_ttl
    optional    integer    body    发布到Queue的消息在被丢弃之前可以存活多长时间
```

## 请求示例

1. 执行 `hcloud RabbitMQ CreateQueue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RabbitMQ CreateQueue --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_delete": true,
    "dead_letter_exchange": "value",
    "dead_letter_routing_key": "value",
    "durable": true,
    "lazy_mode": "value",
    "message_ttl": 1,
    "name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "vhost": "value"
  }
}
```

```bash
hcloud RabbitMQ CreateQueue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    Queue名称
  auto_delete
    boolean    是否自动删除
  durable
    boolean    是否持久化[（AMQP版本默认持久化，不涉及此字段）](tag:hws,hws_hk,hws_eu,srg)
  dead_letter_exchange
    string    死信Exchange名称，消息被拒绝或过期时将重新发布到该Exchange。
  dead_letter_routing_key
    string    死信Exchange的RoutingKey，死信Exchange会发送死信消息到绑定对应RoutingKey的Queue上。
  message_ttl
    integer    发布到Queue的消息在被丢弃之前可以存活多长时间
  lazy_mode
    string    若设置惰性队列，请输入lazy。惰性队列模式会在磁盘上存储尽可能多的消息以减少内存使用；若不设置，队列将消息存储在内存缓存以尽可能快地传递消息。[（AMQP版本默认将消息存储到磁盘，不涉及此字段）](tag:hws,hws_hk,hws_eu,srg)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auto_delete": true,
  "dead_letter_exchange": "string",
  "dead_letter_routing_key": "string",
  "durable": true,
  "lazy_mode": "lazy",
  "message_ttl": 60000,
  "name": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
