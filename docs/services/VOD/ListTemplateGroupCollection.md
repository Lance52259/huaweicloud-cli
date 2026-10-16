# ListTemplateGroupCollection

查询转码模板组集合

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/asset/template-collection/transcodings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --group_collection_id
    optional    string    query    模板组集合id
  --limit
    optional    integer    query    每页记录数。默认为10，范围[1,100]。指定group_collection_id时该参数无效。<br/>
  --offset
    optional    integer    query    偏移量。默认为0。指定group_collection_id时该参数无效。<br/>
```

## 请求示例

1. 执行 `hcloud VOD ListTemplateGroupCollection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ListTemplateGroupCollection --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "group_collection_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud VOD ListTemplateGroupCollection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  template_group_collection_list.[N].group_collection_id
    string    模板组集合id<br/>
  template_group_collection_list.[N].name
    string    模板组集合名称<br/>
  template_group_collection_list.[N].description
    string    模板介绍<br/>
  template_group_collection_list.[N].template_group_list.[N].group_id
    string    模板组id<br/>
  template_group_collection_list.[N].template_group_list.[N].name
    string    模板组名称<br/>
  template_group_collection_list.[N].template_group_list.[N].status
    string    是否默认<br/>
  template_group_collection_list.[N].template_group_list.[N].type
    string    模板组类型<br/>
  template_group_collection_list.[N].template_group_list.[N].auto_encrypt
    integer    是否自动加密。
    
    取值如下：
    - 0：表示不加密。
    - 1：表示需要加密。
    
    默认值：0。
    
    加密与转码必须要一起进行，当需要加密时，转码参数不能为空，且转码输出格式必须要为HLS。
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].video.quality
    string    画质。
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].video.width
    integer    视频宽度。
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].video.height
    integer    视频高度。
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].video.bitrate
    integer    码率。
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].video.frame_rate
    integer    帧率（默认为1，1代表自适应，单位是帧每秒）。
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].audio.sample_rate
    integer    音频采样率(有效值范围)
    - 1：AUDIO_SAMPLE_AUTO
    - 2：AUDIO_SAMPLE_22050
    - 3：AUDIO_SAMPLE_32000
    - 4：AUDIO_SAMPLE_44100
    - 5：AUDIO_SAMPLE_48000
    - 6：AUDIO_SAMPLE_96000
    
    默认值为1。
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].audio.bitrate
    integer    音频码率（单位：Kbps）。
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].audio.channels
    integer    声道数(有效值范围)
    - 1：AUDIO_CHANNELS_1
    - 2：AUDIO_CHANNELS_2
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].format
    string    格式。
  template_group_collection_list.[N].template_group_list.[N].watermark_template_ids.[N]
    array<string>    绑定的水印模板组ID数组<br/>
  template_group_collection_list.[N].template_group_list.[N].description
    string    模板介绍<br/>
  template_group_collection_list.[N].template_group_list.[N].common.pvc
    string    高清低码开关。
  template_group_collection_list.[N].template_group_list.[N].common.pvc_version
    string    高清低码版本。
  template_group_collection_list.[N].template_group_list.[N].common.video_codec
    string    视频编码格式。
  template_group_collection_list.[N].template_group_list.[N].common.audio_codec
    string    音频编码格式(有效值范围)
    - 1：AUDIO_CODECTYPE_AAC
    - 2：AUDIO_CODECTYPE_HEAAC1
    - 3：AUDIO_CODECTYPE_HEAAC2
    - 4：AUDIO_CODECTYPE_MP3
    
    默认值为1。
  template_group_collection_list.[N].template_group_list.[N].common.hls_interval
    integer    分片时长(默认为5秒)。
  total
    integer    总记录条数<br/>
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "template_group_collection_list": [
    {
      "group_collection_id": "9751249d25f14587b212544d6fd8dcf8",
      "name": "test",
      "template_group_list": [
        {
          "auto_encrypt": 0,
          "common": {
            "audio_codec": "AAC",
            "hls_interval": 0,
            "pvc": null,
            "pvc_version": null,
            "video_codec": null
          },
          "description": null,
          "group_id": "9751249d25f14587b212544d6fd8dcf8",
          "name": "test112",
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
          "status": "0",
          "type": "custom_template_group",
          "watermark_template_ids": null
        }
      ]
    }
  ],
  "total": 1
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
