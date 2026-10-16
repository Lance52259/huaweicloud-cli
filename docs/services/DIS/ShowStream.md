# ShowStream

本接口用于查询指定通道的详情。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/streams/{{stream_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --stream_name
    required    string    path    需要查询的通道名称。
  --limit_partitions
    optional    integer    query    单次请求返回的最大分区数。
  --start_partitionId
    optional    string    query    从该分区值开始返回分区列表，返回的分区列表不包括此分区。
```

## 请求示例

```bash
hcloud DIS ShowStream --cli-profile=profileName --project_id=value --stream_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  stream_name
    string    通道名称。
  create_time
    integer    通道创建的时间，13位时间戳。
  last_modified_time
    integer    通道最近一次修改的时间，13位时间戳。
  status
    string    通道的当前状态。
    
    - CREATING：创建中
    - RUNNING：运行中
    - TERMINATING：删除中
    - TERMINATED：已删除
  stream_type
    string    通道类型。
    
    - COMMON：普通通道，表示1MB带宽。
    - ADVANCED：高级通道，表示5MB带宽。
  partitions.[N].status
    string    分区的当前状态。
    
    - CREATING：创建中
    - ACTIVE：可用
    - DELETED：删除中
    - EXPIRED：已过期
  partitions.[N].partition_id
    string    分区的唯一标识符。
  partitions.[N].hash_range
    string    分区的可能哈希键值范围。
  partitions.[N].sequence_number_range
    string    分区的序列号范围。
  partitions.[N].parent_partitions
    string    父分区。
  has_more_partitions
    boolean    是否还有更多满足请求条件的分区。
    
    - 是：true。
    - 否：false。
  retention_period
    integer    数据保留时长，单位是小时。
  stream_id
    string    通道唯一标示符。
  data_type
    string    源数据类型。
    
    - BLOB：存储在数据库管理系统中的一组二进制数据。
    - JSON：一种开放的文件格式，以易读的文字为基础，用来传输由属性值或者序列性的值组成的数据对象。
    - CSV：纯文本形式存储的表格数据，分隔符默认采用逗号。
    
    缺省值：BLOB。
  data_schema
    string    用于描述用户JSON、CSV格式的源数据结构，采用Avro Schema的语法描述。Avro介绍您也可以点击[这里](http://avro.apache.org/docs/current/#schemas)查看。
  compression_format
    string    数据的压缩类型，目前支持：
    
    - snappy
    
    - gzip
    
    - zip
    
    默认不压缩。
  csv_properties.delimiter
    string    数据分隔符。
  writable_partition_count
    integer    可写分区总数量（只包含ACTIVE状态的分区）。
  readable_partition_count
    integer    可读分区总数量（包含ACTIVE与DELETED状态的分区）。
  update_partition_counts.[N].create_timestamp
    integer    扩缩容操作执行时间戳，13位时间戳。
  update_partition_counts.[N].src_partition_count
    integer    扩缩容操作前分区数量。
  update_partition_counts.[N].target_partition_count
    integer    扩缩容操作后分区数量。
  update_partition_counts.[N].result_code
    integer    扩缩容操作响应码。
  update_partition_counts.[N].result_msg
    integer    扩缩容操作响应信息。
  update_partition_counts.[N].auto_scale
    boolean    本次扩缩容操作是否为自动扩缩容。
    
    - true：自动扩缩容。
    - false：手动扩缩容。
  tags.[N].key
    string    键。
    
    - 不能为空。
    
    - 对于同一资源键值唯一。
    
    - 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  tags.[N].value
    string    值。
    
    - 长度不超过43个字符。
    
    - 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
    
    - 只能包含数字、字母、中划线“-”、下划线“_”。
  sys_tags.[N].key
    string    键。
    
    - 不能为空。
    
    - 值必须为_sys_enterprise_project_id。
  sys_tags.[N].value
    string    值。
    
    - 对应的是企业项目ID，需要在企业管理页面获取。
    
    - 36位UUID。
  auto_scale_enabled
    boolean    是否开启自动扩缩容。
    
    - true：开启自动扩缩容。
    - false：关闭自动扩缩容。
    
    默认不开启。
  auto_scale_min_partition_count
    integer    当自动扩缩容启用时，自动缩容的最小分片数。
  auto_scale_max_partition_count
    integer    当自动扩缩容启用时，自动扩容的最大分片数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auto_scale_enabled": false,
  "auto_scale_max_partition_count": 0,
  "auto_scale_min_partition_count": 0,
  "create_time": 1593569685875,
  "data_type": "BLOB",
  "has_more_partitions": false,
  "last_modified_time": "1599050091026,",
  "partitions": [
    {
      "hash_range": "[0 : 9223372036854775807]",
      "partition_id": "shardId-0000000000",
      "sequence_number_range": "[289911 : 289927]",
      "status": "ACTIVE"
    }
  ],
  "readable_partition_count": 1,
  "retention_period": 24,
  "status": "RUNNING",
  "stream_id": "8QM3Nt9YTLOwtUVYJhO",
  "stream_name": "newstream",
  "stream_type": "COMMON",
  "tags": [],
  "writable_partition_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
