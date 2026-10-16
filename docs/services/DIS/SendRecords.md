# SendRecords

本接口用于上传数据到DIS通道中。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --records.[N].data
    required    string    body    需要上传的数据。
    
    上传的数据为序列化之后的二进制数据（Base64编码后的字符串）。
    
    比如需要上传字符串“data”，“data”经过Base64编码之后是“ZGF0YQ==”。
  --stream_name
    required    string    body    已创建的通道名称。
  --records.[N].explicit_hash_key
    optional    string    body    用于明确数据需要写入分区的哈希值，此哈希值将覆盖“partition_key”的哈希值。
    
    取值范围：0~long.max
  --records.[N].partition_id
    optional    string    body    通道的分区标识符。
    可定义为如下两种样式：
    - shardId-0000000000
    - 0
    
    比如一个通道有三个分区，那么分区标识符分别为0, 1, 2，或者shardId-0000000000, shardId-0000000001, shardId-0000000002
  --records.[N].partition_key
    optional    string    body    数据将写入的分区。
    
    说明：
    
    如果传了partition_id参数，则优先使用partition_id参数。如果partition_id没有传，则使用partition_key。
  --stream_id
    optional    string    body    通道唯一标识符。
    
    当使用stream_name没有找到对应通道且stream_id不为空时，会使用stream_id去查找通道。
    
    说明：
    
    上传数据到被授权的通道时，必须配置此参数。
```

## 请求示例

1. 执行 `hcloud DIS SendRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS SendRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "records": [
      {
        "data": "value",
        "explicit_hash_key": "value",
        "partition_id": "value",
        "partition_key": "value"
      }
    ],
    "stream_id": "value",
    "stream_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DIS SendRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  failed_record_count
    integer    上传失败的数据数量。
  records.[N].partition_id
    string    数据上传到的分区ID。
  records.[N].sequence_number
    string    数据上传到的序列号。序列号是每个记录的唯一标识符。序列号由DIS在数据生产者调用PutRecords操作以添加数据到DIS数据通道时DIS服务自动分配的。同一分区键的序列号通常会随时间变化增加。PutRecords请求之间的时间段越长，序列号越大。
  records.[N].error_code
    string    错误码。
  records.[N].error_message
    string    错误消息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed_record_count": 0,
  "records": [
    {
      "error_code": "string",
      "error_message": "string",
      "partition_id": "string",
      "sequence_number": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
