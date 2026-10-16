# CreateExchange

创建Exchange。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`PUT /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/exchanges`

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
    required    string    body    Exchange名称
  --type
    required    string    body    **参数解释**：
    Exchange类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - direct：该类型Exchange会将消息路由到Routing Key完全匹配的Queue中。
    - fanout：该类型Exchange会将消息路由到所有与其绑定的Queue中。
    - topic：该类型Exchange将Routing Key进行通配符匹配，然后将消息路由到匹配成功的Queue中。
    - headers：该类型Exchange与Routing Key无关，而与消息中的Headers属性信息相关。Exchange根据消息中的Headers属性键值对和绑定的属性键值对进行匹配，根据匹配情况路由消息。
    **默认取值**：
    不涉及。
  --arguments
    optional    object    body    参数列表
  --durable
    optional    boolean    body    是否持久化[（AMQP版本默认持久化，不涉及此参数）](tag:hws,hws_hk,hws_eu)。
  --internal
    optional    boolean    body    内部Exchange[（AMQP版本不支持内部Exchange，不涉及此参数）](tag:hws,hws_hk,hws_eu)。
```

## 请求示例

1. 执行 `hcloud RabbitMQ CreateExchange --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RabbitMQ CreateExchange --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "arguments": "value",
    "auto_delete": true,
    "durable": true,
    "internal": true,
    "name": "value",
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "vhost": "value"
  }
}
```

```bash
hcloud RabbitMQ CreateExchange --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  durable
    boolean    是否持久化
  default
    boolean    是否是默认Exchange
  internal
    boolean    是否是内部Exchange
  arguments
    object    参数列表
  name
    string    Exchange名称
  auto_delete
    boolean    是否自动删除
  type
    string    **参数解释**：
    Exchange类型。
    **取值范围**：
    - direct：该类型Exchange会将消息路由到Routing Key完全匹配的Queue中。
    - fanout：该类型Exchange会将消息路由到所有与其绑定的Queue中。
    - topic：该类型Exchange将Routing Key进行通配符匹配，然后将消息路由到匹配成功的Queue中。
    - headers：该类型Exchange与Routing Key无关，而与消息中的Headers属性信息相关。Exchange根据消息中的Headers属性键值对和绑定的属性键值对进行匹配，根据匹配情况路由消息。
  vhost
    string    所属Vhost
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "arguments": {},
  "auto_delete": false,
  "default": false,
  "durable": true,
  "internal": false,
  "name": "exchange_name_demo",
  "type": "direct",
  "vhost": "default"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
