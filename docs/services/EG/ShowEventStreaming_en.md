# ShowEventStreaming

This API is used to obtain the details of an event stream.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/eventstreamings/{{eventstreaming_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --eventstreaming_id
    required    string    path    Event stream ID.
```

## Examples

```bash
hcloud EG ShowEventStreaming --cli-profile=profileName --project_id=value --eventstreaming_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Event stream name. The value must be unique under a tenant. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit.
  description
    string    Description of the event stream.
  source.source_kafka.addr
    string    Kafka connection address.
  source.source_kafka.group
    string    Kafka consumer group.
  source.source_kafka.instance_name
    string    Kafka instance name.
  source.source_kafka.security_protocol
    string    Security protocol.
  source.source_kafka.instance_id
    string    Kafka instance ID.
  source.source_kafka.topic
    string    Kafka topic name.
  source.source_kafka.seek_to
    string    Consumption offset.
  source.source_kafka.enable_sasl_ssl
    boolean    Whether to enable SASL_SSL.
  source.source_kafka.sasl_mechanism
    string    SASL authentication mechanism.
  source.source_kafka.ssl_certificate_url
    string    SASL certificate URL, which is a URL in OBS.
  source.source_kafka.ssl_certificate_pwd
    string    SASL certificate password.
  source.source_kafka.user_name
    string    Username.
  source.source_kafka.password
    string    Password.
  source.source_mobile_rocketmq.group_id
    string    Consumer group ID.
  source.source_mobile_rocketmq.instance_id
    string    Instance ID.
  source.source_mobile_rocketmq.topic
    string    topic
  source.source_mobile_rocketmq.tag
    string    Tag.
  source.source_mobile_rocketmq.authentication_required
    boolean    Indicates whether authentication is required.
  source.source_mobile_rocketmq.msg_trace_switch
    boolean    Whether message tracing is required.
  source.source_mobile_rocketmq.access_key
    string    AccessKey
  source.source_mobile_rocketmq.secret_key
    string    SecretKey
  source.source_mobile_rocketmq.message_model
    string    Subscription mode.
  source.source_mobile_rocketmq.addr_type
    string    Access type.
  source.source_mobile_rocketmq.addr
    string    Address.
  source.source_mobile_rocketmq.sdk_url
    string    Client SDK.
  source.source_mobile_rocketmq.consume_timeout
    integer    Consumption timeout.
  source.source_mobile_rocketmq.message_type
    string    Message type.
  source.source_mobile_rocketmq.suspend_time
    integer    Retry waiting time.
  source.source_mobile_rocketmq.max_reconsumer_times
    integer    Maximum retries.
  source.source_mobile_rocketmq.consumer_thread_nums
    integer    Consumption threads.
  source.source_mobile_rocketmq.consumer_batch_max_size
    integer    Maximum number of messages that can be consumed in a batch.
  source.source_mobile_rocketmq.consumer_max_wait
    integer    Maximum waiting duration for batch consumption, in seconds.
  source.source_mobile_rocketmq.vpc_id
    string    VPC ID.
  source.source_mobile_rocketmq.subnet_id
    string    Subnet ID.
  source.source_community_rocketmq.instance_name
    string    Instance name. This parameter is required only for DMS for RocketMQ.
  source.source_community_rocketmq.instance_id
    string    Instance ID. This parameter is required only for DMS for RocketMQ.
  source.source_community_rocketmq.addr
    string    RocketMQ connection address.
  source.source_community_rocketmq.group
    string    Consumer group.
  source.source_community_rocketmq.topic
    string    Topic name.
  source.source_community_rocketmq.tag
    string    Tag.
  source.source_community_rocketmq.vpc_id
    string    VPC ID.
  source.source_community_rocketmq.subnet_id
    string    Subnet ID.
  source.source_community_rocketmq.ssl_enable
    boolean    Whether to enable SSL.
  source.source_community_rocketmq.enable_acl
    boolean    Indicates whether to enable ACL.
  source.source_community_rocketmq.access_key
    string    Username.
  source.source_community_rocketmq.secret_key
    string    Secret key.
  source.source_community_rocketmq.message_type
    string    Message type.
  source.source_community_rocketmq.consume_timeout
    integer    Consumption timeout.
  source.source_community_rocketmq.consumer_thread_nums
    integer    Number of consumption threads.
  source.source_community_rocketmq.consumer_batch_max_size
    integer    Maximum number of messages that can be consumed in a batch.
  source.source_community_rocketmq.max_reconsume_times
    integer    Maximum number of retries. The value -1 indicates that the retry is performed continuously.
  source.source_community_rocketmq.suspend_current_queue_time_millis
    integer    Retry interval, in milliseconds.
  source.source_dms_rocketmq.instance_name
    string    Instance name. This parameter is required only for DMS for RocketMQ.
  source.source_dms_rocketmq.instance_id
    string    Instance ID. This parameter is required only for DMS for RocketMQ.
  source.source_dms_rocketmq.group
    string    Consumer group.
  source.source_dms_rocketmq.topic
    string    Topic name.
  source.source_dms_rocketmq.tag
    string    Tag.
  source.source_dms_rocketmq.ssl_enable
    boolean    Whether to enable SSL.
  source.source_dms_rocketmq.enable_acl
    boolean    Indicates whether to enable ACL.
  source.source_dms_rocketmq.access_key
    string    Username.
  source.source_dms_rocketmq.secret_key
    string    Secret key.
  source.source_dms_rocketmq.message_type
    string    Consumption mode. The consumption mode varies according to the message production sequence. 1. Orderly production with orderly consumption: Messages are sent in order and consumed in the same order within a group.  2. Orderly production with concurrent consumption: Messages are sent in order and consumed concurrently, as close to order as possible. 3. Disorderly production with orderly consumption: Messages are sent out of order and consumed in queue order, not necessarily matching the send order.  4. Disorderly production with concurrent consumption: Messages are sent out of order and consumed concurrently, as close to order as possible.
  source.source_dms_rocketmq.engine_version
    string    RocketMQ instance version.
  source.source_dms_rocketmq.consume_timeout
    integer    Consumption timeout.
  source.source_dms_rocketmq.consumer_thread_nums
    integer    Number of consumption threads.
  source.source_dms_rocketmq.consumer_batch_max_size
    integer    Maximum number of messages that can be consumed in a batch.
  source.source_dms_rocketmq.max_reconsume_times
    integer    Maximum number of retries. The value -1 indicates that the retry is performed continuously.
  source.source_dms_rocketmq.suspend_current_queue_time_millis
    integer    Retry interval, in milliseconds.
  source.name
    string    Event source type name.
  sink.sink_fg.invoke_type
    string    Function invocation mode, which can be asynchronous or synchronous.
  sink.sink_fg.urn
    string    Function URN.
  sink.sink_fg.agency
    string    Tenant agency.
  sink.sink_kafka.topic
    string    Topic name.
  sink.sink_kafka.keyTransform.[N].type
    string    Type of the transform rule.
  sink.sink_kafka.keyTransform.[N].value
    string    For a constant type rule, the field is the constant content definition.
    For a variable type rule, the field is a variable definition and the content must be a JSON object string.
    A maximum of 100 variables are supported, and nested structures are not supported.
    The variable name can contain a maximum of 64 characters. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit and cannot start with HC..
    The variable value expression can be a constant or JSONPath expression. The string length cannot exceed 1024 characters.
  sink.sink_kafka.keyTransform.[N].template
    string    Template definition of the rule content when the rule is of the variable type. Defined variables can be referenced.
  sink.sink_kafka.connectionId
    string    Connection ID.
  sink.sink_obs.access_key
    string    AK
  sink.sink_obs.secret_key
    string    SK
  sink.sink_obs.obs_bucket
    string    Bucket.
  sink.sink_obs.obs_path
    string    Dump directory.
  sink.sink_obs.time_format
    string    Time directory format.
  sink.name
    string    Event target name.
  rule_config.transform.type
    string    Type of the transform rule.
  rule_config.transform.value
    string    For a constant type rule, the field is the constant content definition.
    For a variable type rule, the field is a variable definition and the content must be a JSON object string.
    A maximum of 100 variables are supported, and nested structures are not supported.
    The variable name can contain a maximum of 64 characters. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit and cannot start with HC..
    The variable value expression can be a constant or JSONPath expression. The string length cannot exceed 1024 characters.
  rule_config.transform.template
    string    Template definition of the rule content when the rule is of the variable type. Defined variables can be referenced.
  rule_config.filter
    object    Filter rule.
  option.thread_num
    integer    Concurrency.
  option.batch_window.count
    integer    Number of messages to push in a batch. Range: 1–10,000.
  option.batch_window.time
    integer    Number of retries.
  option.batch_window.interval
    integer    Batch push interval. Range: 0s to 15s.
  status
    string    Event stream status.
  id
    string    Event stream ID.
  created_time
    string    Creation time.
  updated_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_time": "string",
  "description": "this is a test eventstreaming",
  "id": "string",
  "name": "test-eventstreaming",
  "option": {
    "batch_window": {
      "count": 500,
      "interval": 0,
      "time": 10
    },
    "thread_num": 3
  },
  "rule_config": {
    "filter": {},
    "transform": {
      "template": "{\"contant_boolean\": ${contant_boolean},\"contant_string\": \"${contant_string!\\\"default\\\"}\",\"varaible_string\": \"${contant_boolean}\",\"varaible_json_object\": ${varaible_json_object!\"null\"}}",
      "type": "VARIABLE",
      "value": "{\"contant_boolean\": true,\"contant_string\": \"constant\",\"varaible_string\": \"$.data.string\",\"varaible_json_object\": \"$.data.object\"}"
    }
  },
  "sink": {
    "name": "HC.FunctionGraph",
    "sink_fg": {
      "agency": "string",
      "invoke_type": "SYNC/ASYNC",
      "urn": "String"
    },
    "sink_kafka": {
      "connectionId": "string",
      "keyTransform": [
        {
          "template": "{\"contant_boolean\": ${contant_boolean},\"contant_string\": \"${contant_string!\\\"default\\\"}\",\"varaible_string\": \"${contant_boolean}\",\"varaible_json_object\": ${varaible_json_object!\"null\"}}",
          "type": "VARIABLE",
          "value": "{\"contant_boolean\": true,\"contant_string\": \"constant\",\"varaible_string\": \"$.data.string\",\"varaible_json_object\": \"$.data.object\"}"
        }
      ],
      "topic": "string"
    },
    "sink_obs": {
      "access_key": "string",
      "obs_bucket": "string",
      "obs_path": "string",
      "secret_key": "string",
      "time_format": "yyyy"
    }
  },
  "source": {
    "name": "HC.DMS_ROCKETMQ",
    "source_community_rocketmq": {
      "access_key": "string",
      "addr": "10.10.10.10:8100",
      "consume_timeout": 0,
      "consumer_batch_max_size": 0,
      "consumer_thread_nums": 0,
      "enable_acl": true,
      "group": "group-test",
      "instance_id": "instance-id-test",
      "instance_name": "instance-name-test",
      "max_reconsume_times": 0,
      "message_type": "normal",
      "secret_key": "string",
      "ssl_enable": true,
      "subnet_id": "string",
      "suspend_current_queue_time_millis": 0,
      "tag": "string",
      "topic": "topic-test",
      "vpc_id": "string"
    },
    "source_dms_rocketmq": {
      "access_key": "string",
      "consume_timeout": 0,
      "consumer_batch_max_size": 0,
      "consumer_thread_nums": 0,
      "enable_acl": true,
      "engine_version": "4.x",
      "group": "group-test",
      "instance_id": "instance-id-test",
      "instance_name": "instance-name-test",
      "max_reconsume_times": 0,
      "message_type": "NORMAL",
      "secret_key": "string",
      "ssl_enable": true,
      "suspend_current_queue_time_millis": 0,
      "tag": "string",
      "topic": "topic-test"
    },
    "source_kafka": {
      "addr": "10.10.10.10:8100",
      "enable_sasl_ssl": true,
      "group": "group-test",
      "instance_id": "instance-id-test",
      "instance_name": "instance-name-test",
      "password": "",
      "sasl_mechanism": "PLAIN",
      "security_protocol": "PLAINTEXT",
      "seek_to": "earliest",
      "ssl_certificate_pwd": "string",
      "ssl_certificate_url": "https://domain/kafka-certs.zip",
      "topic": "topic-test",
      "user_name": ""
    },
    "source_mobile_rocketmq": {
      "access_key": "string",
      "addr": "string",
      "addr_type": "PUBLIC",
      "authentication_required": true,
      "consume_timeout": 0,
      "consumer_batch_max_size": 0,
      "consumer_max_wait": 0,
      "consumer_thread_nums": 0,
      "group_id": "string",
      "instance_id": "string",
      "max_reconsumer_times": 0,
      "message_model": "CLUSTERING",
      "message_type": "NORMAL",
      "msg_trace_switch": true,
      "sdk_url": "string",
      "secret_key": "string",
      "subnet_id": "string",
      "suspend_time": 0,
      "tag": "string",
      "topic": "string",
      "vpc_id": "string"
    }
  },
  "status": "running",
  "updated_time": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
