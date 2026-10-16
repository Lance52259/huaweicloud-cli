# ShowCursor

本接口用于获取数据游标。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cursors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --partition-id
    required    string    query    通道的分区标识符。
    
    可定义为如下两种样式：
    
    - shardId-0000000000
    - 0
    
    比如一个通道有三个分区，那么分区标识符分别为0, 1, 2，或者shardId-0000000000, shardId-0000000001, shardId-0000000002
  --stream-name
    required    string    query    已创建的通道名称。
  --cursor-type
    optional    string    query    游标类型。
    
    - AT_SEQUENCE_NUMBER：从特定序列号（即starting-sequence-number定义的序列号）所在的记录开始读取数据。此类型为默认游标类型。
    
    - AFTER_SEQUENCE_NUMBER：从特定序列号（即starting-sequence-number定义的序列号）后的记录开始读取数据。
    
    - TRIM_HORIZON：从最早被存储至分区的有效记录开始读取。例如，某租户使用DIS的通道，分别上传了三条数据A1，A2，A3。N天后（设定A1已过期，A2和A3仍在有效期范围内），该租户需要下载此三条数据，并选择了TRIM_HORIZON这种下载方式。那么用户可下载的数据将从A2开始读取。
    
    - LATEST：从分区中的最新记录开始读取，此设置可以保证你总是读到分区中最新记录。
    
    - AT_TIMESTAMP：从特定时间戳（即timestamp定义的时间戳）开始读取。
  --starting-sequence-number
    optional    string    query    序列号。序列号是每个记录的唯一标识符。序列号由DIS在数据生产者调用PutRecords操作以添加数据到DIS数据通道时DIS服务自动分配的。同一分区键的序列号通常会随时间变化增加。PutRecords请求之间的时间段越长，序列号越大。
    
    序列号与游标类型AT_SEQUENCE_NUMBER和AFTER_SEQUENCE_NUMBER强相关，二者共同确定读取数据的位置。
    
    取值范围：0~9223372036854775807。
  --timestamp
    optional    integer    query    开始读取数据记录的时间戳，与游标类型AT_TIMESTAMP强相关，二者共同确定读取数据的位置。
    
    说明：
    
    此时间戳精确到毫秒。
```

## 请求示例

1. 执行 `hcloud DIS ShowCursor --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS ShowCursor --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cursor-type": "value",
    "partition-id": "value",
    "starting-sequence-number": "value",
    "stream-name": "value",
    "timestamp": 1
  }
}
```

```bash
hcloud DIS ShowCursor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  partition_cursor
    string    数据游标。
    
    取值范围：1~512个字符。
    
    说明：
    
    数据游标有效期为5分钟。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "partition_cursor": "eyJnZXRJdGVyYXRvclBhcmFtIjp7InN0cmVhbS1uYW1lIjoianpjIiwicGFydGl0aW9uLWlkIjoiMCIsImN1cnNvci10eXBlIjoiQVRfU0VRVUVOQ0VfTlVNQkVSIiwic3RhcnRpbmctc2VxdWVuY2UtbnVtYmVyIjoiMTAifSwiZ2VuZXJhdGVUaW1lc3RhbXAiOjE1MDYxNTk1NjM0MDV9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
