# UpdateEventStreaming

This API is used to update an event stream.

- Service: EG (EG)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/eventstreamings/{{eventstreaming_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --eventstreaming_id
    required    string    path    Event stream ID.
  --name
    required    string    body    Event stream name. The value must be unique under a tenant. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit.
  --description
    optional    string    body    Description of the event stream.
  --option.batch_window.count
    optional    integer    body    Number of messages to push in a batch. Range: 1–10,000.
  --option.batch_window.interval
    optional    integer    body    Batch push interval. Range: 0s to 15s.
  --option.batch_window.time
    optional    integer    body    Number of retries.
  --option.thread_num
    optional    integer    body    Concurrency.
  --rule_config.filter
    optional    object    body    Filter rule.
  --rule_config.transform.template
    optional    string    body    Template definition of the rule content when the rule is of the variable type. Defined variables can be referenced.
  --rule_config.transform.type
    optional    string    body    Type of the transform rule.
  --rule_config.transform.value
    optional    string    body    For a constant type rule, the field is the constant content definition.
    For a variable type rule, the field is a variable definition and the content must be a JSON object string.
    A maximum of 100 variables are supported, and nested structures are not supported.
    The variable name can contain a maximum of 64 characters. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit and cannot start with HC..
    The variable value expression can be a constant or JSONPath expression. The string length cannot exceed 1024 characters.
  --sink.name
    optional    string    body    Event target name.
  --sink.sink_fg.agency
    optional    string    body    Tenant agency.
  --sink.sink_fg.invoke_type
    optional    string    body    Function invocation mode, which can be asynchronous or synchronous.
  --sink.sink_fg.urn
    optional    string    body    Function URN.
  --sink.sink_kafka.connectionId
    optional    string    body    Connection ID.
  --sink.sink_kafka.keyTransform.[N].template
    optional    string    body    Template definition of the rule content when the rule is of the variable type. Defined variables can be referenced.
  --sink.sink_kafka.keyTransform.[N].type
    optional    string    body    Type of the transform rule.
  --sink.sink_kafka.keyTransform.[N].value
    optional    string    body    For a constant type rule, the field is the constant content definition.
    For a variable type rule, the field is a variable definition and the content must be a JSON object string.
    A maximum of 100 variables are supported, and nested structures are not supported.
    The variable name can contain a maximum of 64 characters. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit and cannot start with HC..
    The variable value expression can be a constant or JSONPath expression. The string length cannot exceed 1024 characters.
  --sink.sink_kafka.topic
    optional    string    body    Topic name.
  --sink.sink_obs.access_key
    optional    string    body    AK
  --sink.sink_obs.obs_bucket
    optional    string    body    Bucket.
  --sink.sink_obs.obs_path
    optional    string    body    Dump directory.
  --sink.sink_obs.secret_key
    optional    string    body    SK
  --sink.sink_obs.time_format
    optional    string    body    Time directory format.
  --source.name
    optional    string    body    Event source type name.
  --source.source_community_rocketmq.access_key
    optional    string    body    Username.
  --source.source_community_rocketmq.addr
    optional    string    body    RocketMQ connection address.
  --source.source_community_rocketmq.consume_timeout
    optional    integer    body    Consumption timeout.
  --source.source_community_rocketmq.consumer_batch_max_size
    optional    integer    body    Maximum number of messages that can be consumed in a batch.
  --source.source_community_rocketmq.consumer_thread_nums
    optional    integer    body    Number of consumption threads.
  --source.source_community_rocketmq.enable_acl
    optional    boolean    body    Indicates whether to enable ACL.
  --source.source_community_rocketmq.group
    optional    string    body    Consumer group.
  --source.source_community_rocketmq.instance_id
    optional    string    body    Instance ID. This parameter is required only for DMS for RocketMQ.
  --source.source_community_rocketmq.instance_name
    optional    string    body    Instance name. This parameter is required only for DMS for RocketMQ.
  --source.source_community_rocketmq.max_reconsume_times
    optional    integer    body    Maximum number of retries. The value -1 indicates that the retry is performed continuously.
  --source.source_community_rocketmq.message_type
    optional    string    body    Message type.
  --source.source_community_rocketmq.secret_key
    optional    string    body    Secret key.
  --source.source_community_rocketmq.ssl_enable
    optional    boolean    body    Whether to enable SSL.
  --source.source_community_rocketmq.subnet_id
    optional    string    body    Subnet ID.
  --source.source_community_rocketmq.suspend_current_queue_time_millis
    optional    integer    body    Retry interval, in milliseconds.
  --source.source_community_rocketmq.tag
    optional    string    body    Tag.
  --source.source_community_rocketmq.topic
    optional    string    body    Topic name.
  --source.source_community_rocketmq.vpc_id
    optional    string    body    VPC ID.
  --source.source_dms_rocketmq.access_key
    optional    string    body    Username.
  --source.source_dms_rocketmq.consume_timeout
    optional    integer    body    Consumption timeout.
  --source.source_dms_rocketmq.consumer_batch_max_size
    optional    integer    body    Maximum number of messages that can be consumed in a batch.
  --source.source_dms_rocketmq.consumer_thread_nums
    optional    integer    body    Number of consumption threads.
  --source.source_dms_rocketmq.enable_acl
    optional    boolean    body    Indicates whether to enable ACL.
  --source.source_dms_rocketmq.engine_version
    optional    string    body    RocketMQ instance version.
  --source.source_dms_rocketmq.group
    optional    string    body    Consumer group.
  --source.source_dms_rocketmq.instance_id
    optional    string    body    Instance ID. This parameter is required only for DMS for RocketMQ.
  --source.source_dms_rocketmq.instance_name
    optional    string    body    Instance name. This parameter is required only for DMS for RocketMQ.
  --source.source_dms_rocketmq.max_reconsume_times
    optional    integer    body    Maximum number of retries. The value -1 indicates that the retry is performed continuously.
  --source.source_dms_rocketmq.message_type
    optional    string    body    Consumption mode. The consumption mode varies according to the message production sequence. 1. Orderly production with orderly consumption: Messages are sent in order and consumed in the same order within a group.  2. Orderly production with concurrent consumption: Messages are sent in order and consumed concurrently, as close to order as possible. 3. Disorderly production with orderly consumption: Messages are sent out of order and consumed in queue order, not necessarily matching the send order.  4. Disorderly production with concurrent consumption: Messages are sent out of order and consumed concurrently, as close to order as possible.
  --source.source_dms_rocketmq.secret_key
    optional    string    body    Secret key.
  --source.source_dms_rocketmq.ssl_enable
    optional    boolean    body    Whether to enable SSL.
  --source.source_dms_rocketmq.suspend_current_queue_time_millis
    optional    integer    body    Retry interval, in milliseconds.
  --source.source_dms_rocketmq.tag
    optional    string    body    Tag.
  --source.source_dms_rocketmq.topic
    optional    string    body    Topic name.
  --source.source_kafka.addr
    optional    string    body    Kafka connection address.
  --source.source_kafka.enable_sasl_ssl
    optional    boolean    body    Whether to enable SASL_SSL.
  --source.source_kafka.group
    optional    string    body    Kafka consumer group.
  --source.source_kafka.instance_id
    optional    string    body    Kafka instance ID.
  --source.source_kafka.instance_name
    optional    string    body    Kafka instance name.
  --source.source_kafka.password
    optional    string    body    Password.
  --source.source_kafka.sasl_mechanism
    optional    string    body    SASL authentication mechanism.
  --source.source_kafka.security_protocol
    optional    string    body    Security protocol.
  --source.source_kafka.seek_to
    optional    string    body    Consumption offset.
  --source.source_kafka.ssl_certificate_pwd
    optional    string    body    SASL certificate password.
  --source.source_kafka.ssl_certificate_url
    optional    string    body    SASL certificate URL, which is a URL in OBS.
  --source.source_kafka.topic
    optional    string    body    Kafka topic name.
  --source.source_kafka.user_name
    optional    string    body    Username.
  --source.source_mobile_rocketmq.access_key
    optional    string    body    AccessKey
  --source.source_mobile_rocketmq.addr
    optional    string    body    Address.
  --source.source_mobile_rocketmq.addr_type
    optional    string    body    Access type.
  --source.source_mobile_rocketmq.authentication_required
    optional    boolean    body    Indicates whether authentication is required.
  --source.source_mobile_rocketmq.consume_timeout
    optional    integer    body    Consumption timeout.
  --source.source_mobile_rocketmq.consumer_batch_max_size
    optional    integer    body    Maximum number of messages that can be consumed in a batch.
  --source.source_mobile_rocketmq.consumer_max_wait
    optional    integer    body    Maximum waiting duration for batch consumption, in seconds.
  --source.source_mobile_rocketmq.consumer_thread_nums
    optional    integer    body    Consumption threads.
  --source.source_mobile_rocketmq.group_id
    optional    string    body    Consumer group ID.
  --source.source_mobile_rocketmq.instance_id
    optional    string    body    Instance ID.
  --source.source_mobile_rocketmq.max_reconsumer_times
    optional    integer    body    Maximum retries.
  --source.source_mobile_rocketmq.message_model
    optional    string    body    Subscription mode.
  --source.source_mobile_rocketmq.message_type
    optional    string    body    Message type.
  --source.source_mobile_rocketmq.msg_trace_switch
    optional    boolean    body    Whether message tracing is required.
  --source.source_mobile_rocketmq.sdk_url
    optional    string    body    Client SDK.
  --source.source_mobile_rocketmq.secret_key
    optional    string    body    SecretKey
  --source.source_mobile_rocketmq.subnet_id
    optional    string    body    Subnet ID.
  --source.source_mobile_rocketmq.suspend_time
    optional    integer    body    Retry waiting time.
  --source.source_mobile_rocketmq.tag
    optional    string    body    Tag.
  --source.source_mobile_rocketmq.topic
    optional    string    body    topic
  --source.source_mobile_rocketmq.vpc_id
    optional    string    body    VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG UpdateEventStreaming --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG UpdateEventStreaming --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "option": {
      "batch_window": {
        "count": 1,
        "interval": 1,
        "time": 1
      },
      "thread_num": 1
    },
    "rule_config": {
      "filter": "value",
      "transform": {
        "template": "value",
        "type": "value",
        "value": "value"
      }
    },
    "sink": {
      "name": "value",
      "sink_fg": {
        "agency": "value",
        "invoke_type": "value",
        "urn": "value"
      },
      "sink_kafka": {
        "connectionId": "value",
        "keyTransform": [
          {
            "template": "value",
            "type": "value",
            "value": "value"
          }
        ],
        "topic": "value"
      },
      "sink_obs": {
        "access_key": "value",
        "obs_bucket": "value",
        "obs_path": "value",
        "secret_key": "value",
        "time_format": "value"
      }
    },
    "source": {
      "name": "value",
      "source_community_rocketmq": {
        "access_key": "value",
        "addr": "value",
        "consume_timeout": 1,
        "consumer_batch_max_size": 1,
        "consumer_thread_nums": 1,
        "enable_acl": true,
        "group": "value",
        "instance_id": "value",
        "instance_name": "value",
        "max_reconsume_times": 1,
        "message_type": "value",
        "secret_key": "value",
        "ssl_enable": true,
        "subnet_id": "value",
        "suspend_current_queue_time_millis": 1,
        "tag": "value",
        "topic": "value",
        "vpc_id": "value"
      },
      "source_dms_rocketmq": {
        "access_key": "value",
        "consume_timeout": 1,
        "consumer_batch_max_size": 1,
        "consumer_thread_nums": 1,
        "enable_acl": true,
        "engine_version": "value",
        "group": "value",
        "instance_id": "value",
        "instance_name": "value",
        "max_reconsume_times": 1,
        "message_type": "value",
        "secret_key": "value",
        "ssl_enable": true,
        "suspend_current_queue_time_millis": 1,
        "tag": "value",
        "topic": "value"
      },
      "source_kafka": {
        "addr": "value",
        "enable_sasl_ssl": true,
        "group": "value",
        "instance_id": "value",
        "instance_name": "value",
        "password": "value",
        "sasl_mechanism": "value",
        "security_protocol": "value",
        "seek_to": "value",
        "ssl_certificate_pwd": "value",
        "ssl_certificate_url": "value",
        "topic": "value",
        "user_name": "value"
      },
      "source_mobile_rocketmq": {
        "access_key": "value",
        "addr": "value",
        "addr_type": "value",
        "authentication_required": true,
        "consume_timeout": 1,
        "consumer_batch_max_size": 1,
        "consumer_max_wait": 1,
        "consumer_thread_nums": 1,
        "group_id": "value",
        "instance_id": "value",
        "max_reconsumer_times": 1,
        "message_model": "value",
        "message_type": "value",
        "msg_trace_switch": true,
        "sdk_url": "value",
        "secret_key": "value",
        "subnet_id": "value",
        "suspend_time": 1,
        "tag": "value",
        "topic": "value",
        "vpc_id": "value"
      }
    }
  },
  "path": {
    "eventstreaming_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG UpdateEventStreaming --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  eventStreamingID
    string    Event stream ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "eventStreamingID": "23709d68-54d5-423b-a6be-03302e893152"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
