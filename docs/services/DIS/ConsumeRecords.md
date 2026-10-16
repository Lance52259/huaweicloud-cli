# ConsumeRecords

本接口用于从DIS通道中下载数据。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --partition-cursor
    required    string    query    数据游标，需要先通过获取数据游标的接口获取。
    
    取值范围：1~512个字符。
    
    说明：
    
    数据游标有效期为5分钟。
  --max_fetch_bytes
    optional    integer    query    每个请求获取记录的最大字节数。
    
    注意：
    
    该值如果小于分区中单条记录的大小，会导致一直无法获取到记录。
```

## 请求示例

```bash
hcloud DIS ConsumeRecords --cli-profile=profileName --project_id=value --partition-cursor=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  records.[N].partition_key
    string    用户上传数据时设置的partition_key。
    
    说明：
    
    上传数据时，如果传了partition_key参数，则下载数据时可返回此参数。如果上传数据时，未传partition_key参数，而是传入partition_id，则不返回partition_key。
  records.[N].sequence_number
    string    该条数据的序列号。
  records.[N].data
    string    下载的数据。
    
    下载的数据为序列化之后的二进制数据（Base64编码后的字符串）。
    
    比如下载数据接口返回的数据是“ZGF0YQ==”，“ZGF0YQ==”经过Base64解码之后是“data”。
  records.[N].timestamp
    integer    记录写入DIS的时间戳。
  records.[N].timestamp_type
    string    时间戳类型。
    
    - CreateTime：创建时间。
  next_partition_cursor
    string    下一个迭代器。
    
    说明：
    
    数据游标有效期为5分钟。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "next_partition_cursor": "eyJpdGVyR2VuVGltZSI6MTQ5MDk1MDE1Nzc0NywiU3RyZWFtTmFtZSI6IjY2MCIsIlNoYXJkSWQiOiIwIiwiU2hhcmRJdGVyYXRvclR5cGUiOiJBVF9TRVFVRU5DRV9OVU1CRVIiLCJTdGFydGluZ1NlcXVlbmNlTnVtYmVyIjoiMjIiLCJUaW1lU3RhbXAiOjB9",
  "records": [
    {
      "data": "MTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEx",
      "partition_key": "0",
      "sequence_number": "485",
      "timestamp": 1527577402541,
      "timestamp_type": "CreateTime"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
