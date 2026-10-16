# ShowCesHierarchy

查询实例在CES的监控层级关系。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/ces-hierarchy`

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
```

## 请求示例

```bash
hcloud RabbitMQ ShowCesHierarchy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dimensions.[N].name
    string    **参数解释**：
    监控维度名称。
    **取值范围**：
    不涉及。
  dimensions.[N].metrics.[N]
    array<string>    **参数解释**：
    监控指标名称。
  dimensions.[N].key_name.[N]
    array<string>    **参数解释**：
    监控查询使用的key。
  dimensions.[N].dim_router.[N]
    array<string>    **参数解释**：
    监控维度路由。
  instance_ids.[N].name
    string    **参数解释**：
    实例ID。
    **取值范围**：
    不涉及。
  nodes.[N].name
    string    **参数解释**：
    节点名称。
    **取值范围**：
    不涉及。
  nodes.[N].available_zone
    string    **参数解释**：
    可用区。
    **取值范围**：
    不涉及。
  queues.[N].name
    string    **参数解释**：
    Queue名称。
    **取值范围**：
    不涉及。
  queues.[N].vhost
    string    **参数解释**：
    对应的Vhost。
    **取值范围**：
    不涉及。
  vhosts.[N].name
    string    **参数解释**：
    Vhost名称。
    **取值范围**：
    不涉及。
  exchanges.[N].name
    string    **参数解释**：
    Exchange名称。  
    **取值范围**：
    不涉及。
  exchanges.[N].vhost
    string    **参数解释**：
    对应的Vhost。     
    **取值范围**：
    不涉及。
  groups.[N].name
    string    **参数解释**：
    消费组名称。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dimensions": [
    {
      "dim_router": [
        "rabbitmq_instance_id"
      ],
      "key_name": [
        "instance_ids"
      ],
      "metrics": [
        "connections",
        "channels",
        "queues",
        "consumers",
        "messages_ready",
        "messages_unacknowledged",
        "publish",
        "deliver",
        "deliver_no_ack",
        "deliver_get",
        "instance_bytes_in_rate",
        "instance_bytes_out_rate",
        "instance_disk_usage"
      ],
      "name": "rabbitmq_instance_id"
    },
    {
      "dim_router": [
        "rabbitmq_instance_id",
        "rabbitmq_node"
      ],
      "key_name": [
        "nodes"
      ],
      "metrics": [
        "fd_used",
        "socket_used",
        "proc_used",
        "mem_used",
        "disk_free",
        "rabbitmq_alive",
        "rabbitmq_disk_usage",
        "rabbitmq_cpu_usage",
        "rabbitmq_cpu_core_load",
        "rabbitmq_memory_usage",
        "rabbitmq_disk_read_await",
        "rabbitmq_disk_write_await",
        "rabbitmq_node_bytes_in_rate",
        "rabbitmq_node_bytes_out_rate",
        "rabbitmq_node_queues",
        "rabbitmq_memory_high_watermark",
        "rabbitmq_disk_insufficient"
      ],
      "name": "rabbitmq_node"
    },
    {
      "dim_router": [
        "rabbitmq_instance_id",
        "rabbitmq_queue"
      ],
      "key_name": [
        "queues"
      ],
      "metrics": [
        "queue_messages_unacknowledged",
        "queue_messages_ready"
      ],
      "name": "rabbitmq_queue"
    }
  ],
  "exchanges": [
    {
      "name": "direct_exchange",
      "vhost": "default"
    }
  ],
  "groups": [],
  "instance_ids": [
    {
      "name": "0e16280d-7451-4f5b-80fa-f210372ce657"
    }
  ],
  "nodes": [
    {
      "available_zone": "xx-xxx-xx",
      "name": "dms-vm-0e16280d-rabbitmq-0"
    },
    {
      "available_zone": "xx-xxx-xx",
      "name": "dms-vm-0e16280d-rabbitmq-1"
    },
    {
      "available_zone": "xx-xxx-xx",
      "name": "dms-vm-0e16280d-rabbitmq-2"
    }
  ],
  "queues": [
    {
      "name": "Vhost-17130843__Queue-21084756",
      "vhost": "default"
    }
  ],
  "vhosts": [
    {
      "name": "default"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
