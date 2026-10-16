# ListVhosts

查询Vhost列表。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用[查询所有实例列表](ListInstancesDetails.xml)接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页查询单页数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~50。
    **默认取值**：
    10。
  --offset
    optional    integer    query    **参数解释**：
    分页查询偏移量，表示从此偏移量开始查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0。
```

## 请求示例

```bash
hcloud RabbitMQ ListVhosts --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    **参数解释**：
    当前显示的Vhost数量
    **取值范围**：
    不涉及。
  total
    integer    **参数解释**：
    查询到的Vhost总数
    **取值范围**：
    不涉及。
  items.[N].name
    string    **参数解释**：
    Vhost名称。
    **取值范围**：
    不涉及。
  items.[N].tracing
    boolean    **参数解释**：
    是否开启消息轨迹[（AMQP版本不涉及此字段）](tag:hws,hws_hk,hws_eu,srg)。
    **取值范围**：
    - true：开启。
    - false：不开启。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "name": "/",
      "tracing": false
    },
    {
      "name": "test-vhost1",
      "tracing": false
    },
    {
      "name": "test-vhost10",
      "tracing": false
    },
    {
      "name": "test-vhost2",
      "tracing": false
    },
    {
      "name": "test-vhost3",
      "tracing": false
    },
    {
      "name": "test-vhost4",
      "tracing": false
    },
    {
      "name": "test-vhost5",
      "tracing": false
    },
    {
      "name": "test-vhost6",
      "tracing": false
    },
    {
      "name": "test-vhost7",
      "tracing": false
    },
    {
      "name": "test-vhost8",
      "tracing": false
    }
  ],
  "size": 10,
  "total": 13
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
