# ListLiveStreamsOnline

查询直播中的流信息

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/realtime/streams`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --publish_domain
    required    string    query    推流域名
  --app
    optional    string    query    应用名
  --limit
    optional    integer    query    每页记录数，取值范围[1,100]，默认值10
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --stream
    optional    string    query    流名，用于单流查询，携带stream参数时app不能缺省
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live ListLiveStreamsOnline/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListLiveStreamsOnline/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "limit": 1,
    "offset": 1,
    "publish_domain": "value",
    "stream": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live ListLiveStreamsOnline/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_page
    integer    总条页数
  total_num
    integer    总条目数
  offset
    integer    偏移量
  limit
    integer    每页条目数
  request_id
    string    请求唯一标识
  streams.[N].publish_domain
    string    域名
  streams.[N].app
    string    应用名
  streams.[N].stream
    string    流名
  streams.[N].video_codec
    string    视频编码方式
    - H264
    - H265
  streams.[N].audio_codec
    string    音频编码方式
    - AAC
  streams.[N].video_frame_rate
    integer    视频帧率
  streams.[N].audio_frame_rate
    integer    音频帧率
  streams.[N].video_bitrate
    integer    视频码率
  streams.[N].audio_bitrate
    integer    音频码率
  streams.[N].resolution
    string    视频分辨率
  streams.[N].client_ip
    string    推流设备的ip
  streams.[N].start_time
    string    开始推流时刻 UTC格式 2006-01-02T15:04:05Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 10,
  "offset": 0,
  "request_id": "56b9f4dc-b282-48e0-a1a9-c50ffb06b687",
  "streams": [
    {
      "app": "live",
      "audio_bitrate": 68,
      "audio_codec": "AAC",
      "audio_frame_rate": 43,
      "client_ip": "192.168.0.100",
      "publish_domain": "push.example.huawei.com",
      "resolution": "640x360",
      "start_time": "2006-01-02T15:04:05Z",
      "stream": "test",
      "video_bitrate": 588,
      "video_codec": "H264",
      "video_frame_rate": 15
    }
  ],
  "total_num": 10,
  "total_page": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
