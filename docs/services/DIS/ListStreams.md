# ListStreams

本接口用户查询当前租户创建的所有通道。

查询时，需要指定从哪个通道开始返回通道列表和单次请求需要返回的最大数量。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/streams`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    单次请求返回通道列表的最大数量。
  --start_stream_name
    optional    string    query    从该通道开始返回通道列表，返回的通道列表不包括此通道名称。
    
    如果需要分页查询，第一页查询时不传该字段。返回结果has_more_streams为true时，进行下一页查询，start_stream_name传入第一页查询结果的最后一条通道名称。
```

## 请求示例

```bash
hcloud DIS ListStreams --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_number
    integer    当前租户所有通道数量。
  stream_names.[N]
    array<string>    满足当前请求条件的通道名称的列表。
  has_more_streams
    boolean    是否还有更多满足条件的通道。
    
    - true：是
    - false：否
  stream_info_list.[N].stream_name
    string    通道名称。
  stream_info_list.[N].create_time
    integer    通道创建的时间，13位时间戳。
  stream_info_list.[N].retention_period
    integer    数据保留时长，单位是小时。
  stream_info_list.[N].status
    string    通道的当前状态。
    
    - CREATING：创建中
    - RUNNING：运行中
    - TERMINATING：删除中
    - TERMINATED：已删除
  stream_info_list.[N].stream_type
    string    通道类型。
    
    - COMMON：普通通道，表示1MB带宽。
    - ADVANCED：高级通道，表示5MB带宽。
  stream_info_list.[N].data_type
    string    源数据类型。
    
    - BLOB：存储在数据库管理系统中的一组二进制数据。
    - JSON：一种开放的文件格式，以易读的文字为基础，用来传输由属性值或者序列性的值组成的数据对象。
    - CSV：纯文本形式存储的表格数据，分隔符默认采用逗号。
    
    缺省值：BLOB。
  stream_info_list.[N].partition_count
    integer    分区数量。
    
    分区是DIS数据通道的基本吞吐量单位。
  stream_info_list.[N].auto_scale_enabled
    boolean    是否开启自动扩缩容。
    
    - true：开启自动扩缩容。
    - false：关闭自动扩缩容。
    
    默认不开启。
  stream_info_list.[N].auto_scale_min_partition_count
    integer    当自动扩缩容启用时，自动缩容的最小分片数。
  stream_info_list.[N].auto_scale_max_partition_count
    integer    当自动扩缩容启用时，自动扩容的最大分片数。
  stream_info_list.[N].tags.[N].key
    string    键。
    
    - 不能为空。
    
    - 对于同一资源键值唯一。
    
    - 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  stream_info_list.[N].tags.[N].value
    string    值。
    
    - 长度不超过43个字符。
    
    - 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
    
    - 只能包含数字、字母、中划线“-”、下划线“_”。
  stream_info_list.[N].sys_tags.[N].key
    string    键。
    
    - 不能为空。
    
    - 值必须为_sys_enterprise_project_id。
  stream_info_list.[N].sys_tags.[N].value
    string    值。
    
    - 对应的是企业项目ID，需要在企业管理页面获取。
    
    - 36位UUID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "has_more_streams": false,
  "stream_info_list": [
    {
      "auto_scale_enabled": false,
      "auto_scale_max_partition_count": 0,
      "auto_scale_min_partition_count": 0,
      "create_time": 1593569685875,
      "data_type": "BLOB",
      "partition_count": 1,
      "retention_period": 24,
      "status": "RUNNING",
      "stream_id": "8QM3Nt9YTLOwtUVYJhO",
      "stream_name": "newstream",
      "stream_type": "COMMON",
      "tags": []
    }
  ],
  "stream_names": [
    "newstream"
  ],
  "total_number": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
