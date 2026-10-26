# ListInstanceConsumerGroupTopics

查询指定消费组的Topic。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/topics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Kafka ListInstanceConsumerGroupTopics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ListInstanceConsumerGroupTopics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Kafka ListInstanceConsumerGroupTopics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
