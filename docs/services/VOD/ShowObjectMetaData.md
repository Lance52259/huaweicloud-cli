# ShowObjectMetaData

查询媒体元数据

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/asset/customization/meta-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --bucket
    required    string    query    obs桶名称
  --limit
    optional    integer    query    列举对象的最大数目，返回的对象列表将是按照字典顺序的最多前limit个对象
  --marker
    optional    string    query    列举桶内对象列表时，指定一个标识符，作为列举时的起始位置，从该标识符以后按对象名的字典顺序返回对象列表
  --object
    optional    string    query    obs对象路径
```

## 请求示例

1. 执行 `hcloud VOD ShowObjectMetaData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ShowObjectMetaData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "bucket": "value",
    "limit": 1,
    "marker": "value",
    "object": "value"
  }
}
```

```bash
hcloud VOD ShowObjectMetaData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bucket
    string    桶名
  next_marker
    string    下次列举对象请求的起始位置。
  object_list.[N].object
    string    对象文件名
  object_list.[N].asset_id
    string    媒资ID
  object_list.[N].meta_data.bitrate
    integer    总码率，单位：bit/秒
  object_list.[N].meta_data.container
    string    封装格式
  object_list.[N].meta_data.duration
    integer    时长，单位：秒
  object_list.[N].meta_data.video_duration
    number    时长，单位：秒
  object_list.[N].meta_data.audio_duration
    number    时长，单位：秒
  object_list.[N].meta_data.float_duration
    number    时长，单位：秒
  object_list.[N].meta_data.height
    integer    视频高度
  object_list.[N].meta_data.width
    integer    视频宽度
  object_list.[N].meta_data.md5
    string    视频md5
  object_list.[N].meta_data.rotate
    number    视频拍摄角度
  object_list.[N].meta_data.size
    integer    文件大小，单位：byte
  object_list.[N].meta_data.video_stream_list.[N].bitrate
    integer    视频码率，单位：bit/s
  object_list.[N].meta_data.video_stream_list.[N].codec
    string    视频编码格式
  object_list.[N].meta_data.video_stream_list.[N].fps
    integer    帧率
  object_list.[N].meta_data.video_stream_list.[N].height
    integer    视频高度
  object_list.[N].meta_data.video_stream_list.[N].width
    integer    视频宽度
  object_list.[N].meta_data.audio_stream_list.[N].codec
    string    音频编码格式
  object_list.[N].meta_data.audio_stream_list.[N].sampling_rate
    integer    音频采样率
  object_list.[N].meta_data.audio_stream_list.[N].bitrate
    integer    音频码率，单位：bit/s
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bucket": "string",
  "next_marker": "string",
  "object_list": [
    {
      "asset_id": "string",
      "meta_data": {
        "audio_duration": 0,
        "audio_stream_list": [
          {
            "bitrate": 0,
            "codec": "string",
            "sampling_rate": 0
          }
        ],
        "bitrate": 0,
        "container": "string",
        "duration": 0,
        "float_duration": 0,
        "height": 0,
        "md5": "string",
        "rotate": 0,
        "size": 0,
        "video_duration": 0,
        "video_stream_list": [
          {
            "bitrate": 0,
            "codec": "string",
            "fps": 0,
            "height": 0,
            "width": 0
          }
        ],
        "width": 0
      },
      "object": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
