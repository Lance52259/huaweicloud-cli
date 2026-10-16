# ListStreams

此接口用于获取所有视频流的详细信息。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/streams`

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
  --limit
    optional    integer    query    返回结果的最大条目数，取值范围为1～1000，必须与offset一起使用。与offset同时缺省时，返回所有结果。该参数适用于所有查询列表的接口。
  --name
    optional    string    query    按照视频流名称过滤，支持模糊查询。
  --offset
    optional    integer    query    查询的开始位置，取值范围为0～100000，必须与limit一起使用。与limit同时缺省时，返回所有结果。该参数适用于所有查询列表的接口。如果offset超过数据总条数，则结果返回空列表。
  --order_by
    optional    string    query    选择按一个字段排序，可选值如下。
    - encode_type：视频流编码格式。
    - access_type：视频接入类型。
    - share_type：视频流共享类型。
    - created_at：视频流创建时间。
    - name：视频流名字。
    - state：视频流状态。
    - retention_state：视频流转储状态。
    
    默认为created_at，按照创建时间排序。需要有offset和limit参数，order_by参数才会生效。
  --retention_state
    optional    string    query    按视频流转储状态过滤，可选值如下。
    - ACTIVE：表示已启用转储。
    - STOPPED：表示未启用转储。
    
    不区分大小写。
  --sort
    optional    string    query    返回结果的排序规则。
    - ASC：表示升序。
    - DESC：表示降序。
    
    默认为ASC，需要有offset和limit参数，sort参数才会生效。
  --stream_state
    optional    string    query    按视频流状态过滤，可选值如下。
    - ACTIVE：表示已激活。
    - STOPPED：表示未激活。
    
    不区分大小写。
```

## 请求示例

1. 执行 `hcloud VIS ListStreams --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS ListStreams --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "retention_state": "value",
    "sort": "value",
    "stream_state": "value"
  }
}
```

```bash
hcloud VIS ListStreams --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  stream_id
    string    视频流ID。
  name
    string    视频流名称。
  encode_type
    string    视频流编码格式。
  access_type
    string    视频接入类型。
  access_key
    string    RTMP视频流的密钥。接入类型（access_type）为RTMP时，才有该参数。
  url
    string    HTTP-FLV视频流的地址。接入类型（access_type）为HTTP-FLV时，才有该参数。
  transfer_protocol
    string    GB视频传输协议（TCP|UDP）。只有当视频介入类型为GB/T28181时，才有该参数。
  share_type
    string    视频流共享类型。
    - PRIVATE：非共享。
    - PUBLIC：共享。
  state
    string    视频流状态。
    - ACTIVE：表示已激活。
    - STOPPED：表示已停用。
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
  retention_state
    string    按视频流转储状态过滤，可选值如下。
    - ACTIVE：表示已启用转储。
    - STOPPED：表示未启用转储。
    
    不区分大小写。
  created_at
    string    视频流创建时间。
  updated_at
    string    视频流更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "access_key": "ALKJOWLKJSDNFGO******KSJDF",
    "access_type": "RTMP",
    "created_at": "2018-12-25T12:59:37Z",
    "description": "",
    "encode_type": "H264",
    "name": "stream_test1",
    "retention": {
      "bucket": "iva-ly-test",
      "path": "testRetention",
      "retention_forever": false,
      "retention_in_hour": 1,
      "slice_in_minute": 5,
      "store_type": "OBS",
      "timezone": "GMT+08:00"
    },
    "retention_state": "ACTIVE",
    "share_type": "PUBLIC",
    "state": "ACTIVE",
    "stream_id": "stream-0BOPSRsT",
    "tag": [
      {
        "key": "group"
      },
      {
        "value": "number1"
      }
    ],
    "updated_at": "2018-12-25T12:59:37Z"
  },
  {
    "access_type": "HTTP-FLV",
    "created_at": "2018-12-25T12:59:37Z",
    "description": "",
    "encode_type": "H264",
    "name": "RTMP******",
    "retention": {
      "bucket": "iva-ly-test",
      "path": "testRetention/",
      "retention_forever": false,
      "retention_in_hour": 1,
      "slice_in_minute": 5,
      "store_type": "OBS",
      "timezone": "GMT+08:00"
    },
    "retention_state": "ACTIVE",
    "share_type": "PUBLIC",
    "state": "ACTIVE",
    "stream_id": "stream-9IzU3TdL",
    "tag": [
      {
        "key": "group",
        "value": "number1"
      }
    ],
    "updated_at": "2018-12-25T12:59:37Z",
    "url": "https://xxxxxxxx.com/live"
  },
  {
    "access_key": "0000",
    "access_type": "GB/T28181",
    "created_at": "2018-12-25T10:52:00Z",
    "description": "",
    "encode_type": "H265",
    "name": "channel_9339084235132000****",
    "retention_state": "STOPPED",
    "share_type": "PUBLIC",
    "state": "STOPPED",
    "stream_id": "stream-0P5g9fQ2",
    "tag": [],
    "updated_at": "2018-12-25T10:52:00Z"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VIS.0005",
  "error_msg": "Invalid request parameter, url can not be null or empty when access type is HTTP-FLV."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
