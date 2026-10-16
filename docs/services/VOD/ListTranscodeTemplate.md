# ListTranscodeTemplate

查询转码模板列表

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/asset/template/transcodings`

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
    optional    string    query    模板id
  --is_default
    optional    boolean    query    是否默认
  --limit
    optional    integer    query    每页记录数。默认为10，范围[1,100]。指定group_id时该参数无效。<br/>
  --offset
    optional    integer    query    偏移量。默认为0。指定group_id时该参数无效。<br/>
  --query_string
    optional    string    query    按照模板名和描述模糊查询。指定group_id时该参数无效。<br/>
```

## 请求示例

1. 执行 `hcloud VOD ListTranscodeTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ListTranscodeTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "group_id": "value",
    "is_default": true,
    "limit": 1,
    "offset": 1,
    "query_string": "value"
  }
}
```

```bash
hcloud VOD ListTranscodeTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  template_group_list.[N].group_id
    string    模板组id<br/>
  template_group_list.[N].name
    string    模板组名称<br/>
  template_group_list.[N].is_default
    boolean    是否设置成默认转码模板<br/>
  template_group_list.[N].type
    string    模板组类型<br/>
  template_group_list.[N].is_auto_encrypt
    boolean    是否开启加密
  template_group_list.[N].additional_manifests.[N].manifest_name_modifier
    string    索引后缀名，后缀名仅支持数字，字母、下划线、中划线。
  template_group_list.[N].additional_manifests.[N].selected_outputs.[N]
    array<string>    选择流名列表，最多支持9路流。
  template_group_list.[N].quality_info_list.[N].video.stream_name
    string    流名，流名仅支持数字、字母、下划线、中划线。
    如果流名不填，则点播会按照video_stream_l{index}形式，生成一个流名。
  template_group_list.[N].quality_info_list.[N].video.quality
    string    画质<br/>
    4K默认分辨率3840*2160，码率8000kbit/s<br/>
    2K默认分辨率2560*1440，码率7000kbit/s<br/>
    FULL_HD默认分辨率1920*1080，码率3000kbit/s<br/>
    HD默认分辨率1280*720，码率1000kbit/s<br/>
    SD默认分辨率854*480，码率600kbit/s<br/>
    FLUENT默认分辨率480*270，码率300kbit/s<br/>
  template_group_list.[N].quality_info_list.[N].video.width
    integer    视频宽度<br/>
  template_group_list.[N].quality_info_list.[N].video.height
    integer    视频高度<br/>
  template_group_list.[N].quality_info_list.[N].video.bitrate
    integer    码率,单位：kbit/s<br/>
  template_group_list.[N].quality_info_list.[N].video.frame_rate
    integer    帧率（默认为0，0代表自适应，单位是帧每秒）<br/>
  template_group_list.[N].quality_info_list.[N].audio.sample_rate
    string    音频采样率(有效值范围)<br/>
    AUDIO_SAMPLE_AUTO (default),
    AUDIO_SAMPLE_22050：22050Hz<br/>
    AUDIO_SAMPLE_32000：32000Hz<br/>
    AUDIO_SAMPLE_44100：44100Hz<br/>
    AUDIO_SAMPLE_48000：48000Hz<br/>
    AUDIO_SAMPLE_96000：96000Hz<br/>
  template_group_list.[N].quality_info_list.[N].audio.bitrate
    integer    音频码率（单位：Kbps）<br/>
  template_group_list.[N].quality_info_list.[N].audio.channels
    string    声道数(有效值范围)<br/>
    AUDIO_CHANNELS_1:单声道<br/>
    AUDIO_CHANNELS_2：双声道<br/>
    AUDIO_CHANNELS_5_1：5.1声道<br/>
  template_group_list.[N].watermark_template_ids.[N]
    array<string>    绑定的水印模板组ID数组<br/>
  template_group_list.[N].description
    string    模板介绍<br/>
  template_group_list.[N].common.pvc
    boolean    高清低码开关<br/>
  template_group_list.[N].common.video_codec
    string    视频编码格式<br/>
  template_group_list.[N].common.audio_codec
    string    音频编码格式<br/>
    AAC：AAC格式 (default)<br/>
    HEAAC1：HEAAC1格式<br/>
    HEAAC2：HEAAC2格式<br/>
    MP3：MP3格式<br/>
  template_group_list.[N].common.is_black_cut
    boolean    黑边剪裁类型<br/>
  template_group_list.[N].common.format
    string    格式<br/>
  template_group_list.[N].common.hls_interval
    integer    分片时长(默认为5秒)<br/>
  template_group_list.[N].common.upsample
    boolean    上采样<br/>
  template_group_list.[N].common.adaptation
    string    SHORT：短边自适应<br/>
    LONG：长边自适应<br/>
    NONE：宽高自适应<br/>
  template_group_list.[N].common.preset
    integer    编码质量等级，取值[0,2] 0表示当前现网方式默认方式，1表示转码效率优先，2表示转码质量优先。<br/>
  template_group_list.[N].common.max_iframes_interval
    integer    I帧最大间隔，取值范围：[2，10]。默认值：5，单位秒。<br/>
  template_group_list.[N].common.hls_audio_separate
    boolean    转码后音频是否独立存储。<br/>
  template_group_list.[N].common.hls_segment_type
    string    分片的封装格式，目前支持TS和FMP4，默认TS格式。
  total
    integer    总记录条数<br/>
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "template_group_list": [
    {
      "common": {
        "adaptation": "NONE",
        "audio_codec": "AAC",
        "hls_interval": 0,
        "is_black_cut": false,
        "pvc": false,
        "upsample": false,
        "video_codec": null
      },
      "description": null,
      "group_id": "9751249d25f14587b212544d6fd8dcf8",
      "is_auto_encrypt": false,
      "is_default": false,
      "name": "non_transcoding_template_group",
      "quality_info_list": [
        {
          "audio": null,
          "format": "UNKNOW",
          "video": {
            "bitrate": 0,
            "frame_rate": 0,
            "height": 0,
            "quality": "UNKNOW",
            "width": 0
          }
        }
      ],
      "type": "non_transcoding_template_group",
      "watermark_template_ids": null
    }
  ],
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
