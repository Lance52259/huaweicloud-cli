# CreateTemplateGroup

创建自定义转码模板组。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/asset/template_group/transcodings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --name
    required    string    body    模板组名称。
  --type
    required    string    body    模板组类型。
  --auto_encrypt
    optional    integer    body    是否自动加密。
    
    取值如下：
    - 0：表示不加密。
    - 1：表示需要加密。
    
    默认值：0。
    
    加密与转码必须要一起进行，当需要加密时，转码参数不能为空，且转码输出格式必须要为HLS。
  --common.audio_codec
    optional    string    body    音频编码格式(有效值范围)
    - 1：AUDIO_CODECTYPE_AAC
    - 2：AUDIO_CODECTYPE_HEAAC1
    - 3：AUDIO_CODECTYPE_HEAAC2
    - 4：AUDIO_CODECTYPE_MP3
    
    默认值为1。
  --common.hls_interval
    optional    integer    body    分片时长(默认为5秒)。
  --common.pvc
    optional    string    body    高清低码开关。
  --common.pvc_version
    optional    string    body    高清低码版本。
  --common.video_codec
    optional    string    body    视频编码格式。
  --description
    optional    string    body    模板介绍。
  --quality_info_list.[N].audio.bitrate
    optional    integer    body    音频码率（单位：Kbps）。
  --quality_info_list.[N].audio.channels
    optional    integer    body    声道数(有效值范围)
    - 1：AUDIO_CHANNELS_1
    - 2：AUDIO_CHANNELS_2
  --quality_info_list.[N].audio.sample_rate
    optional    integer    body    音频采样率(有效值范围)
    - 1：AUDIO_SAMPLE_AUTO
    - 2：AUDIO_SAMPLE_22050
    - 3：AUDIO_SAMPLE_32000
    - 4：AUDIO_SAMPLE_44100
    - 5：AUDIO_SAMPLE_48000
    - 6：AUDIO_SAMPLE_96000
    
    默认值为1。
  --quality_info_list.[N].format
    optional    string    body    格式。
  --quality_info_list.[N].video.bitrate
    optional    integer    body    码率。
  --quality_info_list.[N].video.frame_rate
    optional    integer    body    帧率（默认为1，1代表自适应，单位是帧每秒）。
  --quality_info_list.[N].video.height
    optional    integer    body    视频高度。
  --quality_info_list.[N].video.quality
    optional    string    body    画质。
  --quality_info_list.[N].video.width
    optional    integer    body    视频宽度。
  --status
    optional    string    body    是否设置默认。
  --watermark_template_ids.[N]
    optional    array<string>    body    绑定的水印模板组ID数组。
```

## 请求示例

1. 执行 `hcloud VOD CreateTemplateGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD CreateTemplateGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_encrypt": 1,
    "common": {
      "audio_codec": "value",
      "hls_interval": 1,
      "pvc": "value",
      "pvc_version": "value",
      "video_codec": "value"
    },
    "description": "value",
    "name": "value",
    "quality_info_list": [
      {
        "audio": {
          "bitrate": 1,
          "channels": 1,
          "sample_rate": 1
        },
        "format": "value",
        "video": {
          "bitrate": 1,
          "frame_rate": 1,
          "height": 1,
          "quality": "value",
          "width": 1
        }
      }
    ],
    "status": "value",
    "type": "value",
    "watermark_template_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD CreateTemplateGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  group_id
    string    模板组ID<br/>
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
{
  "group_id": "f9b045e0811c482f9de0d436a5927bb6"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
