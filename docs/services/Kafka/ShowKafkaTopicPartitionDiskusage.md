# ShowKafkaTopicPartitionDiskusage

查询Topic在Broker上磁盘占用情况。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/topics/diskusage`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --minSize
    optional    string    query    占用磁盘大小，默认值1G (1K，1M，1G)。
  --percentage
    optional    string    query    占用磁盘大小，查询大于占比的分区。
  --top
    optional    string    query    **参数解释**：
    占用磁盘大小，查询top N。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~1000。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud Kafka ShowKafkaTopicPartitionDiskusage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ShowKafkaTopicPartitionDiskusage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "minSize": "value",
    "percentage": "value",
    "top": "value"
  }
}
```

```bash
hcloud Kafka ShowKafkaTopicPartitionDiskusage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  broker_list.[N].broker_name
    string    Broker名称。
  broker_list.[N].data_disk_size
    string    磁盘容量。
  broker_list.[N].data_disk_use
    string    已使用的磁盘容量。
  broker_list.[N].data_disk_free
    string    剩余可用的磁盘容量。
  broker_list.[N].data_disk_use_percentage
    string    **参数解释**：
    已使用的磁盘容量占比。
    **取值范围**：
    不涉及。
  broker_list.[N].status
    string    **参数解释**：
    状态。
    **取值范围**：
    不涉及。
  broker_list.[N].topic_list.[N].size
    string    磁盘使用量。
  broker_list.[N].topic_list.[N].topic_name
    string    Topic名称。
  broker_list.[N].topic_list.[N].topic_partition
    string    分区。
  broker_list.[N].topic_list.[N].percentage
    number    磁盘使用量的占比。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "broker_list": [
    {
      "broker_name": "broker-0",
      "data_disk_free": "63G",
      "data_disk_size": "66G",
      "data_disk_use": "53M",
      "data_disk_use_percentage": "1",
      "status": "Success get info",
      "topic_list": [
        {
          "percentage": 0.000017339533025568183,
          "size": "12K",
          "topic_name": "topic-test",
          "topic_partition": "2"
        },
        {
          "percentage": 0.000017339533025568183,
          "size": "12K",
          "topic_name": "__consumer_offsets",
          "topic_partition": "4"
        },
        {
          "percentage": 0.000017339533025568183,
          "size": "12K",
          "topic_name": "__consumer_offsets",
          "topic_partition": "3"
        },
        {
          "percentage": 0.000011559688683712121,
          "size": "8.0K",
          "topic_name": "__trace",
          "topic_partition": "6"
        },
        {
          "percentage": 0.000011559688683712121,
          "size": "8.0K",
          "topic_name": "__trace",
          "topic_partition": "4"
        },
        {
          "percentage": 0.000011559688683712121,
          "size": "8.0K",
          "topic_name": "__trace",
          "topic_partition": "2"
        },
        {
          "percentage": 0.000011559688683712121,
          "size": "8.0K",
          "topic_name": "__trace",
          "topic_partition": "0"
        },
        {
          "percentage": 0.000011559688683712121,
          "size": "8.0K",
          "topic_name": "topic-test",
          "topic_partition": "0"
        },
        {
          "percentage": 0.000011559688683712121,
          "size": "8.0K",
          "topic_name": "topic-1568537362",
          "topic_partition": "2"
        },
        {
          "percentage": 0.000011559688683712121,
          "size": "8.0K",
          "topic_name": "__consumer_offsets",
          "topic_partition": "7"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
