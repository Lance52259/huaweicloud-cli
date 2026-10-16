# UpdateTranscodeTemplate

修改转码模板

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/asset/template/transcodings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --group_id
    required    string    body    模板组名称<br/>
  --additional_manifests.[N].manifest_name_modifier
    optional    string    body    索引后缀名，后缀名仅支持数字，字母、下划线、中划线。
  --additional_manifests.[N].selected_outputs.[N]
    optional    array<string>    body    选择流名列表，最多支持9路流。
  --common.adaptation
    optional    string    body    SHORT：短边自适应<br/>
    LONG：长边自适应<br/>
    NONE：宽高自适应<br/>
  --common.audio_codec
    optional    string    body    音频编码格式<br/>
    AAC：AAC格式 (default)<br/>
    HEAAC1：HEAAC1格式<br/>
    HEAAC2：HEAAC2格式<br/>
    MP3：MP3格式<br/>
  --common.format
    optional    string    body    格式<br/>
  --common.hls_audio_separate
    optional    boolean    body    转码后音频是否独立存储。<br/>
  --common.hls_interval
    optional    integer    body    分片时长(默认为5秒)<br/>
  --common.hls_segment_type
    optional    string    body    分片的封装格式，目前支持TS和FMP4，默认TS格式。
  --common.is_black_cut
    optional    boolean    body    黑边剪裁类型<br/>
  --common.max_iframes_interval
    optional    integer    body    I帧最大间隔，取值范围：[2，10]。默认值：5，单位秒。<br/>
  --common.preset
    optional    integer    body    编码质量等级，取值[0,2] 0表示当前现网方式默认方式，1表示转码效率优先，2表示转码质量优先。<br/>
  --common.pvc
    optional    boolean    body    高清低码开关<br/>
  --common.upsample
    optional    boolean    body    上采样<br/>
  --common.video_codec
    optional    string    body    视频编码格式<br/>
  --description
    optional    string    body    模板介绍<br/>
  --is_auto_encrypt
    optional    boolean    body    是否开启加密
  --is_default
    optional    boolean    body    是否是默认转码模板<br/>
  --name
    optional    string    body    模板组名称<br/>
  --quality_info_list.[N].audio.bitrate
    optional    integer    body    音频码率（单位：Kbps）<br/>
  --quality_info_list.[N].audio.channels
    optional    string    body    声道数(有效值范围)<br/>
    AUDIO_CHANNELS_1:单声道<br/>
    AUDIO_CHANNELS_2：双声道<br/>
    AUDIO_CHANNELS_5_1：5.1声道<br/>
  --quality_info_list.[N].audio.sample_rate
    optional    string    body    音频采样率(有效值范围)<br/>
    AUDIO_SAMPLE_AUTO (default),
    AUDIO_SAMPLE_22050：22050Hz<br/>
    AUDIO_SAMPLE_32000：32000Hz<br/>
    AUDIO_SAMPLE_44100：44100Hz<br/>
    AUDIO_SAMPLE_48000：48000Hz<br/>
    AUDIO_SAMPLE_96000：96000Hz<br/>
  --quality_info_list.[N].video.bitrate
    optional    integer    body    码率,单位：kbit/s<br/>
  --quality_info_list.[N].video.frame_rate
    optional    integer    body    帧率（默认为0，0代表自适应，单位是帧每秒）<br/>
  --quality_info_list.[N].video.height
    optional    integer    body    视频高度<br/>
  --quality_info_list.[N].video.quality
    optional    string    body    画质<br/>
    4K默认分辨率3840*2160，码率8000kbit/s<br/>
    2K默认分辨率2560*1440，码率7000kbit/s<br/>
    FULL_HD默认分辨率1920*1080，码率3000kbit/s<br/>
    HD默认分辨率1280*720，码率1000kbit/s<br/>
    SD默认分辨率854*480，码率600kbit/s<br/>
    FLUENT默认分辨率480*270，码率300kbit/s<br/>
  --quality_info_list.[N].video.stream_name
    optional    string    body    流名，流名仅支持数字、字母、下划线、中划线。
    如果流名不填，则点播会按照video_stream_l{index}形式，生成一个流名。
  --quality_info_list.[N].video.width
    optional    integer    body    视频宽度<br/>
  --watermark_template_ids.[N]
    optional    array<string>    body    绑定的水印模板组ID数组<br/>
```

## 请求示例

1. 执行 `hcloud VOD UpdateTranscodeTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD UpdateTranscodeTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "additional_manifests": [
      {
        "manifest_name_modifier": "value",
        "selected_outputs": [
          {}
        ]
      }
    ],
    "common": {
      "adaptation": "value",
      "audio_codec": "value",
      "format": "value",
      "hls_audio_separate": true,
      "hls_interval": 1,
      "hls_segment_type": "value",
      "is_black_cut": true,
      "max_iframes_interval": 1,
      "preset": 1,
      "pvc": true,
      "upsample": true,
      "video_codec": "value"
    },
    "description": "value",
    "group_id": "value",
    "is_auto_encrypt": true,
    "is_default": true,
    "name": "value",
    "quality_info_list": [
      {
        "audio": {
          "bitrate": 1,
          "channels": "value",
          "sample_rate": "value"
        },
        "video": {
          "bitrate": 1,
          "frame_rate": 1,
          "height": 1,
          "quality": "value",
          "stream_name": "value",
          "width": 1
        }
      }
    ],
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
hcloud VOD UpdateTranscodeTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
