# UnpublishAssets

将媒资设置为未发布状态。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/asset/status/unpublish`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --asset_id.[N]
    required    array<string>    body    媒资ID。
```

## 请求示例

1. 执行 `hcloud VOD UnpublishAssets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD UnpublishAssets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_id": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD UnpublishAssets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  asset_info_array.[N].asset_id
    string    媒资ID。
  asset_info_array.[N].status
    string    媒资状态。
    
    取值如下：
    - UNCREATED：未创建（媒资ID不存在 ）
    - DELETED：已删除
    - CANCELLED：上传取消
    - SERVER_ERROR：上传失败（点播服务端故障）
    - UPLOAD_FAILED：上传失败（向OBS上传失败）
    - CREATING：创建中
    - PUBLISHED：已发布
    - WAITING_TRANSCODE：待发布（转码排队中）
    - TRANSCODING：待发布（转码中）
    - TRANSCODE_FAILED：待发布（转码失败）
    - TRANSCODE_SUCCEED：待发布（转码成功）
    - CREATED：待发布（未转码）
    - NO_ASSET：该媒资不存在
    - DELETING：正在删除
    - DELETE_FAILED：删除失败
    - OBS_CREATING：OBS转存方式创建中
    - OBS_CREATE_FAILED： OBS转存失败
    - OBS_CREATE_SUCCESS： OBS转存成功
  asset_info_array.[N].description
    string    媒资子状态或描述信息。
    - 对于媒资异常场景，描述具体的异常原因。
    - 对于正常场景，描述媒资的处理信息。
  asset_info_array.[N].is_multi_transcode
    boolean    是否是多转码模式
  asset_info_array.[N].base_info.title
    string    媒资标题。
    
    长度不超过128个字节，UTF8编码。
  asset_info_array.[N].base_info.video_name
    string    媒资文件名。
  asset_info_array.[N].base_info.description
    string    媒资描述。
    
    长度不超过1024个字节。
  asset_info_array.[N].base_info.category_id
    integer    媒资分类id。
  asset_info_array.[N].base_info.category_name
    string    媒资分类名称。
  asset_info_array.[N].base_info.create_time
    string    媒资创建时间。
    
    格式为yyyymmddhhmmss。必须是与时区无关的UTC时间。
  asset_info_array.[N].base_info.last_modified
    string    媒资最近修改时间。
    
    格式为yyyymmddhhmmss。必须是与时区无关的UTC时间。
  asset_info_array.[N].base_info.video_type
    string    音视频文件类型。
    
    取值如下：
    - 视频文件：MP4、TS、MOV、MXF、MPG、FLV、WMV、AVI、M4V、F4V、MPEG、3GP、ASF、MKV。
    - 音频文件：MP3、OGG、WAV、WMA、APE、FLAC、AAC、AC3、MMF、AMR、M4A、M4R、WV、MP2。
  asset_info_array.[N].base_info.tags
    string    媒资标签。
    
    单个标签不超过16个字节，最多不超过16个标签。
    
    多个用逗号分隔，UTF8编码。
  asset_info_array.[N].base_info.meta_data.pack_type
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
  asset_info_array.[N].base_info.meta_data.codec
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
  asset_info_array.[N].base_info.meta_data.audio_codec
    string    音频编码格式。
    须知：仅在2025/01/01之后创建的媒资元数据/转码产物包含该参数。
  asset_info_array.[N].base_info.meta_data.duration
    integer    视频时长，单位：秒。
    
    若视频的原时长为非整数，则该字段值为原时长的向下取整。
    若视频的原时长小于1，则该字段值为1。
  asset_info_array.[N].base_info.meta_data.duration_ms
    integer    视频时长，单位毫秒。
  asset_info_array.[N].base_info.meta_data.video_size
    integer    视频文件大小。
    
    单位：字节。
  asset_info_array.[N].base_info.meta_data.width
    integer    视频宽度（单位：像素）。
    - 编码为H.264的取值范围：[32,3840]之间2的倍数。
    - 编码为H.265的取值范围：[320,3840]之间4的倍数。
  asset_info_array.[N].base_info.meta_data.hight
    integer    视频高度（单位：像素）。该字段会逐渐废弃，请使用height字段。
    - 编码为H.264的取值范围：[32,2160]之间2的倍数 。
    - 编码为H.265的取值范围：[240,2160]之间4的倍数。
  asset_info_array.[N].base_info.meta_data.height
    integer    视频高度（单位：像素）。
    - 编码为H.264的取值范围：[32,2160]之间2的倍数 。
    - 编码为H.265的取值范围：[240,2160]之间4的倍数。
  asset_info_array.[N].base_info.meta_data.bit_rate
    integer    视频平均码率。
  asset_info_array.[N].base_info.meta_data.frame_rate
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
  asset_info_array.[N].base_info.meta_data.quality
    string    清晰度。
    
    取值如下：
    - FULL_HD：超高清
    - HD：高清
    - SD：标清
    - FLUENT：流畅
    - AD：自适应
    - 2K
    - 4K
  asset_info_array.[N].base_info.meta_data.audio_channels
    integer    音频的声道数。
  asset_info_array.[N].base_info.video_url
    string    原始视频文件的访问地址。
  asset_info_array.[N].base_info.sign_url
    string    原视频文件的OBS临时访问地址,仅媒资详情接口生效
  asset_info_array.[N].base_info.cover_info_array.[N].cover_url
    string    封面文件的下载地址。
  asset_info_array.[N].base_info.subtitle_info.[N].url
    string    字幕文件的下载地址
  asset_info_array.[N].base_info.subtitle_info.[N].id
    integer    字幕文件id
  asset_info_array.[N].base_info.subtitle_info.[N].type
    string    字幕文件类型
  asset_info_array.[N].base_info.subtitle_info.[N].language
    string    字幕文件语言种类
  asset_info_array.[N].base_info.source_path.bucket
    string    OBS的bucket名称。
  asset_info_array.[N].base_info.source_path.location
    string    桶所在的区域名， 如“华北-北京四”的区域名为“cn-north-4”，创建的桶所在区域必须和点播服务所在区域保持一致。
  asset_info_array.[N].base_info.source_path.object
    string    文件的存储路径。
  asset_info_array.[N].base_info.output_path.bucket
    string    OBS的bucket名称。
  asset_info_array.[N].base_info.output_path.location
    string    桶所在的区域名， 如“华北-北京四”的区域名为“cn-north-4”，创建的桶所在区域必须和点播服务所在区域保持一致。
  asset_info_array.[N].base_info.output_path.object
    string    文件的存储路径。
  asset_info_array.[N].play_info_array.[N].play_type
    string    播放协议类型。
    
    取值如下：
    - hls
    - dash
    - mp4
  asset_info_array.[N].play_info_array.[N].group_id
    string    所属转码组Id
  asset_info_array.[N].play_info_array.[N].group_name
    string    所属转码组名称
  asset_info_array.[N].play_info_array.[N].url
    string    播放URL。
  asset_info_array.[N].play_info_array.[N].encrypted
    integer    标记流是否已被加密。
    
    取值如下：
    - 0：表示未加密。
    - 1：表示已被加密。
    
    默认值：0。
  asset_info_array.[N].play_info_array.[N].meta_data.pack_type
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
  asset_info_array.[N].play_info_array.[N].meta_data.codec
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
  asset_info_array.[N].play_info_array.[N].meta_data.audio_codec
    string    音频编码格式。
    须知：仅在2025/01/01之后创建的媒资元数据/转码产物包含该参数。
  asset_info_array.[N].play_info_array.[N].meta_data.duration
    integer    视频时长，单位：秒。
    
    若视频的原时长为非整数，则该字段值为原时长的向下取整。
    若视频的原时长小于1，则该字段值为1。
  asset_info_array.[N].play_info_array.[N].meta_data.duration_ms
    integer    视频时长，单位毫秒。
  asset_info_array.[N].play_info_array.[N].meta_data.video_size
    integer    视频文件大小。
    
    单位：字节。
  asset_info_array.[N].play_info_array.[N].meta_data.width
    integer    视频宽度（单位：像素）。
    - 编码为H.264的取值范围：[32,3840]之间2的倍数。
    - 编码为H.265的取值范围：[320,3840]之间4的倍数。
  asset_info_array.[N].play_info_array.[N].meta_data.hight
    integer    视频高度（单位：像素）。该字段会逐渐废弃，请使用height字段。
    - 编码为H.264的取值范围：[32,2160]之间2的倍数 。
    - 编码为H.265的取值范围：[240,2160]之间4的倍数。
  asset_info_array.[N].play_info_array.[N].meta_data.height
    integer    视频高度（单位：像素）。
    - 编码为H.264的取值范围：[32,2160]之间2的倍数 。
    - 编码为H.265的取值范围：[240,2160]之间4的倍数。
  asset_info_array.[N].play_info_array.[N].meta_data.bit_rate
    integer    视频平均码率。
  asset_info_array.[N].play_info_array.[N].meta_data.frame_rate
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
  asset_info_array.[N].play_info_array.[N].meta_data.quality
    string    清晰度。
    
    取值如下：
    - FULL_HD：超高清
    - HD：高清
    - SD：标清
    - FLUENT：流畅
    - AD：自适应
    - 2K
    - 4K
  asset_info_array.[N].play_info_array.[N].meta_data.audio_channels
    integer    音频的声道数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_info_array": [
    {
      "asset_id": "f488337c31c8e4622f1590735b134c65",
      "base_info": {
        "category_id": -1,
        "category_name": "其他",
        "create_time": "20180209024019",
        "description": "Avatar, test",
        "last_modified": "20180209024019",
        "tags": "mytags",
        "title": "Avatar test test",
        "video_name": "Avatar_480P.mp4",
        "video_type": "MP4"
      },
      "description": "Asset meta download fail, errorCode is VOD.100021010,\nerrorMag is Internal server communication is abnormal",
      "status": "UNCREATED"
    },
    {
      "asset_id": "07ba4d46463355e800c2f42f628f0631",
      "description": "no asset",
      "status": "NOASSET"
    }
  ]
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "VOD.10062",
  "error_msg": "Media asset or resource does not exist, please check."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
