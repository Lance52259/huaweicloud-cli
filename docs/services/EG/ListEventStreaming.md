# ListEventStreaming

查询事件流列表。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eventstreamings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的条目数量，不能小于1或大于1000
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量不能小于0
```

## 请求示例

```bash
hcloud EG ListEventStreaming --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本页数量
  items.[N]
    array<string>    对象列表
```

## 输出示例

### 成功响应示例（HTTP 200）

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
        "thread_num": "3"
      },
      "rule_config": "string",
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
          "ssl_certificate_pwd": null,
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
