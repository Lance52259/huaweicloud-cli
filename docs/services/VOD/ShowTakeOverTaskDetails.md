# ShowTakeOverTaskDetails

查询OBS存量托管任务详情。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/asset/obs/host/stock/task/details`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --task_id
    required    string    query    任务ID。
  --page
    optional    integer    query    分页编号，默认为0。
  --size
    optional    integer    query    每页记录数。
    
    默认10，范围[1,100]
```

## 请求示例

1. 执行 `hcloud VOD ShowTakeOverTaskDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ShowTakeOverTaskDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "page": 1,
    "size": 1,
    "task_id": "value"
  }
}
```

```bash
hcloud VOD ShowTakeOverTaskDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  task_id
    string    任务ID。
  task_status
    string    任务状态。
  assets.[N].asset_id
    string    媒资ID。
  assets.[N].asset_status
    string    媒资状态。
    - "CREATING"：上传中
    - "FAILED"：上传失败
    - "CREATED"：上传成功
    - "PUBLISHED"：已发布
    - "DELETED"：已删除
  assets.[N].transcode_status
    string    转码状态。
    - "UN_TRANSCODE"：未转码
    - "WAITING_TRANSCODE"：等待转码，排队中
    - "TRANSCODING"：转码中
    - "TRANSCODE_SUCCEED"：转码成功
    - "TRANSCODE_FAILED"：转码失败
  assets.[N].base_info.title
    string    媒资标题。
    
    长度不超过128个字节，UTF8编码。
  assets.[N].base_info.video_name
    string    媒资文件名。
  assets.[N].base_info.description
    string    媒资描述。
    
    长度不超过1024个字节。
  assets.[N].base_info.category_id
    integer    媒资分类id。
  assets.[N].base_info.category_name
    string    媒资分类名称。
  assets.[N].base_info.create_time
    string    媒资创建时间。
    
    格式为yyyymmddhhmmss。必须是与时区无关的UTC时间。
  assets.[N].base_info.last_modified
    string    媒资最近修改时间。
    
    格式为yyyymmddhhmmss。必须是与时区无关的UTC时间。
  assets.[N].base_info.video_type
    string    音视频文件类型。
    
    取值如下：
    - 视频文件：MP4、TS、MOV、MXF、MPG、FLV、WMV、AVI、M4V、F4V、MPEG、3GP、ASF、MKV。
    - 音频文件：MP3、OGG、WAV、WMA、APE、FLAC、AAC、AC3、MMF、AMR、M4A、M4R、WV、MP2。
  assets.[N].base_info.tags
    string    媒资标签。
    
    单个标签不超过16个字节，最多不超过16个标签。
    
    多个用逗号分隔，UTF8编码。
  assets.[N].base_info.meta_data.pack_type
    string    视频封装格式。
    
    取值如下：
    - MP4
    - TS
    - MOV
    - MXF
    - MPG
    - FLV
    - WMV
    - MP3
    - WMA
    - APE
    - FLAC
    - AAC
    - AC3
    - MMF
    - AMR
    - M4A
    - M4R
    - OGG
    - WAV
    - WV
    - MP2
    - AVI
    - F4V
    - M4V
    - MPEG
    - HLS
    - DASH
  assets.[N].base_info.meta_data.codec
    string    视频编码格式。
    
    取值如下：
    - MPEG-2
    - MPEG-4
    - H.264
    - H.265
    - WMV
    - Vorbis
    - AAC
    - AC-3
    - AMR
    - APE
    - FLAC
    - MP3
    - MP2
    - WMA
    - PCM
    - ADPCM
    - WavPack
  assets.[N].base_info.meta_data.audio_codec
    string    音频编码格式。
    须知：仅在2025/01/01之后创建的媒资元数据/转码产物包含该参数。
  assets.[N].base_info.meta_data.duration
    integer    视频时长，单位：秒。
    
    若视频的原时长为非整数，则该字段值为原时长的向下取整。
    若视频的原时长小于1，则该字段值为1。
  assets.[N].base_info.meta_data.duration_ms
    integer    视频时长，单位毫秒。
  assets.[N].base_info.meta_data.video_size
    integer    视频文件大小。
    
    单位：字节。
  assets.[N].base_info.meta_data.width
    integer    视频宽度（单位：像素）。
    - 编码为H.264的取值范围：[32,3840]之间2的倍数。
    - 编码为H.265的取值范围：[320,3840]之间4的倍数。
  assets.[N].base_info.meta_data.hight
    integer    视频高度（单位：像素）。该字段会逐渐废弃，请使用height字段。
    - 编码为H.264的取值范围：[32,2160]之间2的倍数 。
    - 编码为H.265的取值范围：[240,2160]之间4的倍数。
  assets.[N].base_info.meta_data.height
    integer    视频高度（单位：像素）。
    - 编码为H.264的取值范围：[32,2160]之间2的倍数 。
    - 编码为H.265的取值范围：[240,2160]之间4的倍数。
  assets.[N].base_info.meta_data.bit_rate
    integer    视频平均码率。
  assets.[N].base_info.meta_data.frame_rate
    integer    帧率（单位：帧每秒）。
    
    取值如下：
    - FRAMERATE_AUTO = 1,
    - FRAMERATE_10 = 2,
    - FRAMERATE_15 = 3,
    - FRAMERATE_2397 = 4, // 23.97 fps
    - FRAMERATE_24 = 5,
    - FRAMERATE_25 = 6,
    - FRAMERATE_2997 = 7, // 29.97 fps
    - FRAMERATE_30 = 8,
    - FRAMERATE_50 = 9,
    - FRAMERATE_60 = 10
    
    默认值：1。
    
    单位：帧每秒。
  assets.[N].base_info.meta_data.quality
    string    清晰度。
    
    取值如下：
    - FULL_HD：超高清
    - HD：高清
    - SD：标清
    - FLUENT：流畅
    - AD：自适应
    - 2K
    - 4K
  assets.[N].base_info.meta_data.audio_channels
    integer    音频的声道数。
  assets.[N].base_info.video_url
    string    原始视频文件的访问地址。
  assets.[N].base_info.sign_url
    string    原视频文件的OBS临时访问地址,仅媒资详情接口生效
  assets.[N].base_info.cover_info_array.[N].cover_url
    string    封面文件的下载地址。
  assets.[N].base_info.subtitle_info.[N].url
    string    字幕文件的下载地址
  assets.[N].base_info.subtitle_info.[N].id
    integer    字幕文件id
  assets.[N].base_info.subtitle_info.[N].type
    string    字幕文件类型
  assets.[N].base_info.subtitle_info.[N].language
    string    字幕文件语言种类
  assets.[N].base_info.source_path.bucket
    string    OBS的bucket名称。
  assets.[N].base_info.source_path.location
    string    桶所在的区域名， 如“华北-北京四”的区域名为“cn-north-4”，创建的桶所在区域必须和点播服务所在区域保持一致。
  assets.[N].base_info.source_path.object
    string    文件的存储路径。
  assets.[N].base_info.output_path.bucket
    string    OBS的bucket名称。
  assets.[N].base_info.output_path.location
    string    桶所在的区域名， 如“华北-北京四”的区域名为“cn-north-4”，创建的桶所在区域必须和点播服务所在区域保持一致。
  assets.[N].base_info.output_path.object
    string    文件的存储路径。
  assets.[N].transcode_info.template_group_name
    string    转码模板组名称。
  assets.[N].transcode_info.output.[N].play_type
    string    协议类型。
    
    取值如下：
    - hls
    - dash
    - mp4
  assets.[N].transcode_info.output.[N].url
    string    播放URL。
  assets.[N].transcode_info.output.[N].group_id
    string    所属转码组Id
  assets.[N].transcode_info.output.[N].group_name
    string    所属转码组名称
  assets.[N].transcode_info.output.[N].encrypted
    integer    标记流是否已被加密。
    
    取值如下：
    - 0：表示未加密。
    - 1：表示已被加密。
  assets.[N].transcode_info.output.[N].quality
    string    清晰度。
    
    取值如下：
    - FLUENT：流畅
    - SD：标清
    - HD：高清
    - FULL_HD：超清
  assets.[N].transcode_info.output.[N].meta_data.pack_type
    string    视频封装格式。
    
    取值如下：
    - MP4
    - TS
    - MOV
    - MXF
    - MPG
    - FLV
    - WMV
    - MP3
    - WMA
    - APE
    - FLAC
    - AAC
    - AC3
    - MMF
    - AMR
    - M4A
    - M4R
    - OGG
    - WAV
    - WV
    - MP2
    - AVI
    - F4V
    - M4V
    - MPEG
    - HLS
    - DASH
  assets.[N].transcode_info.output.[N].meta_data.codec
    string    视频编码格式。
    
    取值如下：
    - MPEG-2
    - MPEG-4
    - H.264
    - H.265
    - WMV
    - Vorbis
    - AAC
    - AC-3
    - AMR
    - APE
    - FLAC
    - MP3
    - MP2
    - WMA
    - PCM
    - ADPCM
    - WavPack
  assets.[N].transcode_info.output.[N].meta_data.audio_codec
    string    音频编码格式。
    须知：仅在2025/01/01之后创建的媒资元数据/转码产物包含该参数。
  assets.[N].transcode_info.output.[N].meta_data.duration
    integer    视频时长，单位：秒。
    
    若视频的原时长为非整数，则该字段值为原时长的向下取整。
    若视频的原时长小于1，则该字段值为1。
  assets.[N].transcode_info.output.[N].meta_data.duration_ms
    integer    视频时长，单位毫秒。
  assets.[N].transcode_info.output.[N].meta_data.video_size
    integer    视频文件大小。
    
    单位：字节。
  assets.[N].transcode_info.output.[N].meta_data.width
    integer    视频宽度（单位：像素）。
    - 编码为H.264的取值范围：[32,3840]之间2的倍数。
    - 编码为H.265的取值范围：[320,3840]之间4的倍数。
  assets.[N].transcode_info.output.[N].meta_data.hight
    integer    视频高度（单位：像素）。该字段会逐渐废弃，请使用height字段。
    - 编码为H.264的取值范围：[32,2160]之间2的倍数 。
    - 编码为H.265的取值范围：[240,2160]之间4的倍数。
  assets.[N].transcode_info.output.[N].meta_data.height
    integer    视频高度（单位：像素）。
    - 编码为H.264的取值范围：[32,2160]之间2的倍数 。
    - 编码为H.265的取值范围：[240,2160]之间4的倍数。
  assets.[N].transcode_info.output.[N].meta_data.bit_rate
    integer    视频平均码率。
  assets.[N].transcode_info.output.[N].meta_data.frame_rate
    integer    帧率（单位：帧每秒）。
    
    取值如下：
    - FRAMERATE_AUTO = 1,
    - FRAMERATE_10 = 2,
    - FRAMERATE_15 = 3,
    - FRAMERATE_2397 = 4, // 23.97 fps
    - FRAMERATE_24 = 5,
    - FRAMERATE_25 = 6,
    - FRAMERATE_2997 = 7, // 29.97 fps
    - FRAMERATE_30 = 8,
    - FRAMERATE_50 = 9,
    - FRAMERATE_60 = 10
    
    默认值：1。
    
    单位：帧每秒。
  assets.[N].transcode_info.output.[N].meta_data.quality
    string    清晰度。
    
    取值如下：
    - FULL_HD：超高清
    - HD：高清
    - SD：标清
    - FLUENT：流畅
    - AD：自适应
    - 2K
    - 4K
  assets.[N].transcode_info.output.[N].meta_data.audio_channels
    integer    音频的声道数。
  assets.[N].transcode_info.exec_desc
    string    执行情况描述。
  assets.[N].transcode_info.transcode_status
    string    转码状态。
    
    取值如下：
    - UN_TRANSCODE：未转码
    - WAITING_TRANSCODE：待转码
    - TRANSCODING：转码中
    - TRANSCODE_SUCCEED：转码成功
    - TRANSCODE_FAILED：转码失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "assets": [],
  "task_id": "973",
  "task_status": "SUCCEED",
  "total": 0
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
