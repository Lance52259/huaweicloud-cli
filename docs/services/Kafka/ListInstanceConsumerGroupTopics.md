# ListInstanceConsumerGroupTopics

查询指定消费组的Topic。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/topics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    引擎。
  --group
    required    string    path    消费组ID。
  --instance_id
    required    string    path    实例ID。
  --limit
    optional    integer    query    当次查询返回的最大Topic个数，默认值为10，取值范围为1~50。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
  --sort_dir
    optional    string    query    排序方式。
    - asc：升序。
    - desc：降序，默认方式。
  --sort_key
    optional    string    query    排序规则：
    - topic：按Topic名称排序。
    - partition：按分区数排序。
    - messages：按消息数量排序，默认方式。
  --topic
    optional    string    query    Topic名称。
```

## 请求示例

1. 执行 `hcloud Kafka ListInstanceConsumerGroupTopics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ListInstanceConsumerGroupTopics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "engine": "value",
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "topic": "value"
  }
}
```

```bash
hcloud Kafka ListInstanceConsumerGroupTopics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topics.[N].topic
    string    Topic名称
  topics.[N].partitions
    integer    分区
  topics.[N].lag
    integer    消息堆积数量
  total
    integer    统计数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "topics": [
    {
      "lag": 0,
      "partitions": 1,
      "topic": "topic-1"
    },
    {
      "lag": 10,
      "partitions": 2,
      "topic": "topic-2"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
