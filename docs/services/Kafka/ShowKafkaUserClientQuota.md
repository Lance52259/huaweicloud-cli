# ShowKafkaUserClientQuota

该接口用于向Kafka实例查询流控的配置，若成功则返回流控配置的列表。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/kafka/{{project_id}}/instances/{{instance_id}}/kafka-user-client-quota`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --limit
    optional    integer    query    查询返回记录的数量限制。
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录。
```

## 请求示例

```bash
hcloud Kafka ShowKafkaUserClientQuota --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.[N].user
    string    用户名。
    
    不对全部用户/客户端限流时，用户名和客户端ID不能同时为空。
  quotas.[N].client
    string    客户端ID。
    
    不对全部用户/客户端限流时，用户名和客户端ID不能同时为空。
  quotas.[N].user-default
    boolean    是否使用用户默认设置。
      - 是：表示对全部用户限流。此时不能同时设置用户名。
      - 否：表示对特定用户限流。此时需要设置用户名。
  quotas.[N].client-default
    boolean    是否使用客户端默认设置。
      - 是：表示对全部客户端限流。此时不能设置客户端ID。
      - 否：表示对特定客户端限流。此时需要设置客户端ID。
  quotas.[N].producer-byte-rate
    integer    生产上限速率（单位为B/s）。
  quotas.[N].consumer-byte-rate
    integer    消费上限速率（单位为B/s）。
    
    > “生产上限速率”和“消费上限速率”不可同时为空。
  count
    integer    用户/客户端流控配置数目。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "quotas": [
    {
      "client": null,
      "client-default": true,
      "consumer-byte-rate": 2097152,
      "producer-byte-rate": 2097152,
      "user": "test",
      "user-default": false
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
