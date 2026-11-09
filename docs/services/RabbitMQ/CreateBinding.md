# CreateBinding

添加绑定。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`POST /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/exchanges/{{exchange}}/binding`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --exchange
    required    string    path    Exchange名称
  --instance_id
    required    string    path    实例ID
  --vhost
    required    string    path    vhost名称，名称中包含/时，需要将/替换为__F_SLASH__，否则会调用失败。例如：Vhost名称为/test，入参值为__F_SLASH__test。
  --destination
    required    string    body    要投递的Exchange或Queue名称
  --destination_type
    required    string    body    **参数解释**：
    绑定目标端类型。
    **约束限制**：
    [不涉及。](tag:sbc,cmcc,tm,hk_tm,ax,hk_sbc)[AMQP版本只支持绑定Queue。](tag:hws,hws_hk,hws_eu,srg)
    **取值范围**：
    - exchange：交换机。
    - queue：队列。
    **默认取值**：
    不涉及。
  --routing_key
    required    string    body    **参数解释**：
    绑定键值，用于告知Exchange应该将消息投递到哪些Queue或Exchange中。
    **约束限制**：
    - 不允许包含+和~。
    - 最长128个字符。
    - 不能包含中文。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RabbitMQ CreateBinding --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RabbitMQ CreateBinding --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "destination": "string",
    "destination_type": "string",
    "routing_key": "string"
  },
  "path": {
    "exchange": "value",
    "instance_id": "value",
    "project_id": "value",
    "vhost": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RabbitMQ CreateBinding --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  source
    string    绑定对象
  destination_type
    string    **参数解释**：
    绑定目标端类型。
    **取值范围**：
    - exchange：交换机。
    - queue：队列。[AMQP版本只支持绑定queue。](tag:hws,hws_hk,hws_eu,srg)
  destination
    string    要投递的Exchange或Queue名称
  routing_key
    string    绑定键值，用于告知Exchange应该将消息投递到哪些Queue中
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "destination": "queue_name",
  "destination_type": "queue",
  "routing_key": "binding_key_demo",
  "source": "exchange_name"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
