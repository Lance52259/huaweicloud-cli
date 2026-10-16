# ListEventStreaming

This API is used to obtain the event stream list.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/eventstreamings`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records displayed on each page. The value must be within the range [1, 1000].
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

```bash
hcloud EG ListEventStreaming --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number.
  size
    integer    Number of records displayed on the current page.
  items.[N]
    array<string>    Object list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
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
  ],
  "size": 1,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
