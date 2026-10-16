# ListTopicPartitions

查询Topic的分区列表

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/kafka/instances/{{instance_id}}/topics/{{topic}}/partitions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例id
  --topic
    required    string    path    主题
  --limit
    optional    integer    query    查询返回记录的数量限制
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录
```

## 请求示例

1. 执行 `hcloud Kafka ListTopicPartitions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ListTopicPartitions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "topic": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Kafka ListTopicPartitions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总条数
  partitions.[N].partition
    integer    分区ID
  partitions.[N].start_offset
    integer    起始偏移量
  partitions.[N].last_offset
    integer    最后偏移量
  partitions.[N].message_count
    integer    分区消息数
  partitions.[N].last_update_time
    integer    最近更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "partitions": [
    {
      "last_offset": 1216303,
      "last_update_time": 1688011291458,
      "message_count": 1216303,
      "partition": 0,
      "start_offset": 0
    },
    {
      "last_offset": 985447,
      "last_update_time": 1688011291469,
      "message_count": 985447,
      "partition": 1,
      "start_offset": 0
    },
    {
      "last_offset": 923340,
      "last_update_time": 1688011291526,
      "message_count": 923340,
      "partition": 2,
      "start_offset": 0
    }
  ],
  "total": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
