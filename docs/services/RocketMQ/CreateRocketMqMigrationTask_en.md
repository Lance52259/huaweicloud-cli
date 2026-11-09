# CreateRocketMqMigrationTask

This API is used to create a metadata migration task.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/metadata`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --name
    required    string    query    **Definition**
    Migration task name. For details about the naming rules, see the API for creating an instance.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --overwrite
    required    string    query    **Definition**
    **true**: Configurations in the metadata file with the same name as the uploaded file will be overwritten. **false**: An error is reported when a topic or group already exists.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --type
    required    string    query    **Definition**
    Migration task type. The value can be **rocketmq** or **rabbitToRocket**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --bindings.[N].destination
    optional    string    body    **Definition**
    Message target.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --bindings.[N].destination_type
    optional    string    body    **Definition**
    Target type.
    **Constraints**
    N/A
    **Range**
    - **exchange**
    - **queue** [RabbitMQ AMQP only supports queue bindings.](tag:hws,hws_hk)
    **Default Value**
    N/A
  --bindings.[N].routing_key
    optional    string    body    **Definition**
    Routing key.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --bindings.[N].source
    optional    string    body    **Definition**
    Message source.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --bindings.[N].vhost
    optional    string    body    **Definition**
    Virtual host name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --exchanges.[N].durable
    optional    boolean    body    **Definition**
    Whether to enable data persistence.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  --exchanges.[N].name
    optional    string    body    **Definition**
    Exchange name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --exchanges.[N].type
    optional    string    body    **Definition**
    Exchange type.
    **Constraints**
    N/A
    **Range**
    - **topic**: Fuzzy match by routing key is supported.
    - **direct**: Messages are routed in exact match by routing key.
    - **fanout**: broadcast mode. Messages are sent to all bound queues, regardless of routing keys.
    - **headers**: Routing is based on the key-value pair in the message header (headers) instead of on the routing key.
    **Default Value**
    N/A
  --exchanges.[N].vhost
    optional    string    body    **Definition**
    Virtual host name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --queues.[N].durable
    optional    boolean    body    **Definition**
    Whether to enable data persistence.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  --queues.[N].name
    optional    string    body    **Definition**
    Queue name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --queues.[N].vhost
    optional    string    body    **Definition**
    Virtual host name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --subscription_group_table.{*}.consume_broadcast_enable
    optional    boolean    body    **Definition**
    Whether to allow broadcast.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  --subscription_group_table.{*}.consume_enable
    optional    boolean    body    **Definition**
    Whether to enable consumption.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    true
  --subscription_group_table.{*}.consume_from_min_enable
    optional    boolean    body    **Definition**
    Whether to enable consumption from the earliest offset.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    true
  --subscription_group_table.{*}.group_name
    optional    string    body    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --subscription_group_table.{*}.notify_consumer_ids_changed_enable
    optional    boolean    body    **Definition**
    Whether to notify consumer ID changes.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    true
  --subscription_group_table.{*}.retry_max_times
    optional    integer    body    **Definition**
    Maximum number of consumption retries.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    16
  --subscription_group_table.{*}.retry_queue_nums
    optional    integer    body    **Definition**
    Maximum number of consumption retries.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    1
  --subscription_group_table.{*}.which_broker_when_consume_slow
    optional    integer    body    **Definition**
    ID of the broker selected for slow consumption
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    1
  --topic_config_table.{*}.order
    optional    boolean    body    **Definition**
    Whether messages are ordered.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - false" No
    **Default Value**
    false
  --topic_config_table.{*}.perm
    optional    integer    body    **Definition**
    Topic permissions.
    **Constraints**
    N/A
    **Range**
    - **PUB**: publish permission.
    - **SUB**: subscribe permission.
    - **PUB|SUB**: subscribe and publish permissions.
    - **DENY**: no permission.
    **Default Value**
    6
  --topic_config_table.{*}.read_queue_nums
    optional    integer    body    **Definition**
    Number of read queues.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    16
  --topic_config_table.{*}.topic_filter_type
    optional    string    body    **Definition**
    Topic filtering type.
    **Constraints**
    N/A
    **Range**
    - **SINGLE_TAG**: single tag
      - **MULTI_TAG**: multiple tags
    **Default Value**
    N/A
  --topic_config_table.{*}.topic_name
    optional    string    body    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --topic_config_table.{*}.topic_sys_flag
    optional    integer    body    **Definition**
    Topic system flag.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    0
  --topic_config_table.{*}.write_queue_nums
    optional    integer    body    **Definition**
    Number of write queues.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    16
  --vhosts.[N].name
    optional    string    body    **Definition**
    Virtual host name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ CreateRocketMqMigrationTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ CreateRocketMqMigrationTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bindings": [
      {
        "destination": "string",
        "destination_type": "string",
        "routing_key": "string",
        "source": "string",
        "vhost": "string"
      }
    ],
    "exchanges": [
      {
        "durable": true,
        "name": "string",
        "type": "string",
        "vhost": "string"
      }
    ],
    "queues": [
      {
        "durable": true,
        "name": "string",
        "vhost": "string"
      }
    ],
    "subscription_group_table": {
      "{*}": {
        "consume_broadcast_enable": true,
        "consume_enable": true,
        "consume_from_min_enable": true,
        "group_name": "string",
        "notify_consumer_ids_changed_enable": true,
        "retry_max_times": 0,
        "retry_queue_nums": 0,
        "which_broker_when_consume_slow": 0
      }
    },
    "topic_config_table": {
      "{*}": {
        "order": true,
        "perm": 0,
        "read_queue_nums": 0,
        "topic_filter_type": "string",
        "topic_name": "string",
        "topic_sys_flag": 0,
        "write_queue_nums": 0
      }
    },
    "vhosts": [
      {
        "name": "string"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "name": "value",
    "overwrite": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ CreateRocketMqMigrationTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    **Definition**
    Task ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "6cf4dcd3-8471-4139-8b5b-8a3a71f704c7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
