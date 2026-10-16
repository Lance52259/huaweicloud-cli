# ListStreamInfos

此接口用于获取指定视频流的详细信息。

说明：Stream_Flow_Info中部分字段数据暂时无法提供，数据内容无意义。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/streams/{{stream_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --stream_name
    required    string    path    视频流名称
```

## 请求示例

```bash
hcloud VIS ListStreamInfos --cli-profile=profileName --project_id=value --stream_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_type
    string    视频接入类型（例如HTTP-FLV、RTMP、GB/T28181）。
  updated_at
    string    视频流更新时间。
  share_type
    string    视频流共享类型。
    - PRIVATE：非共享。
    - PUBLIC：共享。
  stream_id
    string    视频流ID。
  access_key
    string    RTMP视频流的密钥。接入类型（access_type）为RTMP时，才有该参数。
  url
    string    HTTP-FLV视频流的地址。接入类型（access_type）为HTTP-FLV时，才有该参数。
  transfer_protocol
    string    GB视频传输协议（TCP|UDP）。只有当视频接入类型为GB/T28181时，才有该参数。
  name
    string    视频流名称。
  created_at
    string    视频流创建时间。
  description
    string    视频流描述信息。
  state
    string    视频流状态。
    - ACTIVE：表示已激活。
    - STOPPED：表示已停用。
    
    默认为STOPPED。
  tag.[N].key
    string    标签的键。最大长度为36个UNICODE字符（一-鿿），可以包含大小写字母、数字、中划线（-）或者下划线（_），不能包含其他的特殊字符。
  tag.[N].value
    string    标签的值。最大长度为43个UNICODE字符（一-鿿），可以包含大小写字母、数字、点（.）、中划线（-）或者下划线（_），不能包含其他的特殊字符，也可以为空字符串。
  retention.retention_in_hour
    integer    保存时长，以小时为单位。
  retention.Retention_forever
    boolean    是否永久保存。
  retention.store_type
    string    转储位置，可为“obs”，即存储到华为云对象存储OBS上。
  retention.bucket
    string    OBS桶名。
  retention.path
    string    OBS目录。
  retention.timezone
    string    时区信息。
  retention.slice_in_minute
    integer    分片长度，以分钟为单位。取值范围为1～60，默认为5。
  stream_flow_info.is_publishing
    boolean    视频流是否在推流/拉流。
    - RTMP类型: 表示是否正在推流。
    - HTTP-FLV类型: 表示是否正在从URL中拉取视频数据。
  stream_flow_info.bw_out
    string    出流带宽。 正在推流（即is_publishing为true）时会返回该字段。
    
    注：暂时无法提供该数据，数据内容无意义。
  stream_flow_info.bw_in
    string    推流码率。正在推流（即is_publishing为true）时会返回该字段。
  stream_flow_info.bw_video
    string    视频带宽。正在推流（即is_publishing为true）时会返回该字段。
    
    注：暂时无法提供该数据，数据内容无意义。
  stream_flow_info.bw_audio
    string    音频带宽。正在推流（即is_publishing为true）时会返回该字段。
    
    注：暂时无法提供该数据，数据内容无意义。
  stream_flow_info.bytes_out
    string    出流总量。
    
    注：暂时无法提供该数据，数据内容无意义。
  stream_flow_info.bytes_in
    string    入流总量。
    
    注：暂时无法提供该数据，数据内容无意义。
  stream_flow_info.num_play_clients
    string    正在拉取该视频流数据的客户端数量。正在推流(即is_publishing为true)时会返回该字段。
  stream_flow_info.meta.video.codec
    string    视频编码格式。
  stream_flow_info.meta.video.width
    string    视频分辨率水平方向像素。
  stream_flow_info.meta.video.height
    string    视频分辨率垂直方向像素。
  encode_type
    string    视频流编码格式。
  retention_state
    string    按视频流转储状态过滤，可选值如下。
    - ACTIVE：表示已启用转储。
    - STOPPED：表示未启用转储。
    
    不区分大小写。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_key": "ALKJOWLKJSDNFGO******KSJDF",
  "access_type": "RTMP",
  "description": "",
  "encode_type": "H264",
  "name": "stream_test1",
  "retention": {
    "bucket": "iva-ly-test",
    "path": "testRetention/",
    "retention_forever": false,
    "retention_in_hour": 1,
    "slice_in_minute": 5,
    "state": "ACTIVE",
    "store_type": "OBS",
    "timezone": "GMT+08:00"
  },
  "share_type": "PUBLIC",
  "state": "ACTIVE",
  "stream_flow_info": {
    "bw_audio": "100 Kb/s",
    "bw_in": "100 Kb/s",
    "bw_out": "100 Kb/s",
    "bw_video": "100 Kb/s",
    "bytes_in": "110.28 MB",
    "bytes_out": "131.469 MB",
    "is_publishing": true,
    "meta": {
      "video": {
        "codec": "H264",
        "height": 600,
        "width": 400
      }
    },
    "num_play_clients": 2
  },
  "stream_id": "stream-0P5g9fQ2",
  "tag": [
    {
      "key": "group",
      "value": "number1"
    }
  ],
  "updated_at": "2018-12-25T12:59:37Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VIS.0202",
  "error_msg": "The entered stream ID does not exist."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
