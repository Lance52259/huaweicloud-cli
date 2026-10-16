# ShowConsumerState

本接口用于查询APP消费状态。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apps/{{app_name}}/streams/{{stream_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_name
    required    string    path    需要查询的App名称。
  --stream_name
    required    string    path    需要查询的通道名称。
  --checkpoint_type
    required    string    query    Checkpoint类型。
    
    - LAST_READ：在数据库中只记录序列号。
  --limit
    optional    integer    query    单次请求返回的最大分区数。最小值是1，最大值是1000；默认值是100。
  --start_partition_id
    optional    string    query    从该分区值开始返回分区列表，返回的分区列表不包括此分区。
```

## 请求示例

1. 执行 `hcloud DIS ShowConsumerState --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS ShowConsumerState --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "app_name": "value",
    "project_id": "value",
    "stream_name": "value"
  },
  "query": {
    "checkpoint_type": "value",
    "limit": 1,
    "start_partition_id": "value"
  }
}
```

```bash
hcloud DIS ShowConsumerState --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  has_more
    boolean    是否还有更多满足条件的App。
    
    - true：是。
    - false：否。
  stream_name
    string    要查询的通道名称。
  app_name
    string    要查询的APP的名称，用户数据消费程序的唯一标识符。
  partition_consuming_states.[N].partition_id
    string    通道的分区标识符。 可定义为如下两种样式： - shardId-0000000000 - 0 比如一个通道有三个分区，那么分区标识符分别为0, 1, 2，或者shardId-0000000000, shardId-0000000001, shardId-0000000002
  partition_consuming_states.[N].sequence_number
    string    需要提交的序列号，用来记录该通道的消费检查点，需要保证该序列号处于有效范围内。
  partition_consuming_states.[N].latest_offset
    integer    索引位置, 最新的一条索引位置。
  partition_consuming_states.[N].earliest_offset
    integer    索引位置, 最早的一条索引位置。
  partition_consuming_states.[N].checkpoint_type
    string    Checkpoint类型。
    - LAST_READ：在数据库中只记录序列号。
  partition_consuming_states.[N].status
    string    分区的当前状态。
    - CREATING：创建中
    - ACTIVE：可用
    - DELETED：删除中
    - EXPIRED：已过期
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_name": "newapp",
  "partition_consuming_states": [
    {
      "checkpoint_type": "LAST_READ",
      "earliest_offset": "10",
      "latest_offset": "1000",
      "partition_id": "2",
      "sequence_number": "485"
    }
  ],
  "stream_name": "newstream"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
