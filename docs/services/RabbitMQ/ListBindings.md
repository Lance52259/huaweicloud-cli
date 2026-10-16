# ListBindings

查询Exchange绑定信息列表。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/exchanges/{{exchange}}/binding`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --exchange
    required    string    path    Exchange名称
  --instance_id
    required    string    path    实例ID
  --vhost
    required    string    path    vhost名称，名称中包含/时，需要将/替换为__F_SLASH__，否则会调用失败。例如：Vhost名称为/test，入参值为__F_SLASH__test。
```

## 请求示例

```bash
hcloud RabbitMQ ListBindings --cli-profile=profileName --project_id=value --exchange=value --instance_id=value --vhost=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    当前显示数量
  total
    integer    查询结果总数
  items.[N].source
    string    **参数解释**：
    Exchange名称。
    **取值范围**：
    不涉及。
  items.[N].destination_type
    string    **参数解释**：
    绑定目标的类型。
    **取值范围**：
    - exchange：交换机。
    - queue：队列。
  items.[N].destination
    string    **参数解释**：
    绑定目标。
    **取值范围**：
    不涉及。
  items.[N].routing_key
    string    **参数解释**：
    绑定键值。
    **取值范围**：
    不涉及。
  items.[N].properties_key
    string    **参数解释**：
    经过URL转译后routing_key。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "destination": "queue-test",
      "destination_type": "queue",
      "properties_key": "test-routing-key",
      "routing_key": "test-routing-key",
      "source": "exchange-test"
    }
  ],
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
