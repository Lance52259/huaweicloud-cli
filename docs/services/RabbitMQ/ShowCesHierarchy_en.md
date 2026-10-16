# ShowCesHierarchy

This API is used to query instance monitoring dimensions.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/ces-hierarchy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for [querying all instances](ListInstancesDetails.xml) to obtain it. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RabbitMQ ShowCesHierarchy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  dimensions.[N].name
    string    **Definition**:
    Monitoring dimension name.
    **Range**:
    N/A
  dimensions.[N].metrics.[N]
    array<string>    **Definition**:
    Metric name.
  dimensions.[N].key_name.[N]
    array<string>    **Definition**:
    Key used for monitoring query.
  dimensions.[N].dim_router.[N]
    array<string>    **Definition**:
    Monitoring dimension route.
  instance_ids.[N].name
    string    **Definition**
    Instance ID.
    **Range**
    N/A
  nodes.[N].name
    string    **Definition**
    Node name.
    **Range**
    N/A
  nodes.[N].available_zone
    string    **Definition**:
    AZ.
    **Range**:
    N/A
  queues.[N].name
    string    **Definition**
    Topic name.
    **Range**
    N/A
  queues.[N].vhost
    string    **Definition**:
    Corresponding virtual host.
    **Range**:
    N/A
  vhosts.[N].name
    string    **Definition**:
    Virtual host name.
    **Range**:
    N/A
  exchanges.[N].name
    string    **Definition**:
    Exchange name.
    **Range**:
    N/A
  exchanges.[N].vhost
    string    **Definition**:
    Corresponding virtual host.
    **Range**:
    N/A
  groups.[N].name
    string    **Definition**
    Consumer group name.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
