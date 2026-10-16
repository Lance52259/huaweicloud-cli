# UploadMetaDataByUrl

基于音视频源文件URL，将音视频文件离线拉取上传到点播服务。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/asset/upload_by_url`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --upload_metadatas.[N].title
    required    string    body    媒资标题，长度不超过128个字节，UTF-8编码。
  --upload_metadatas.[N].url
    required    string    body    音视频源文件URL。
    
    
    > URL必须以扩展名结尾，暂只支持http和https协议。
  --upload_metadatas.[N].video_type
    required    string    body    上传音视频文件的格式。
    
    取值如下：
    - 视频文件：MP4、TS、MOV、MXF、MPG、FLV、WMV、AVI、M4V、F4V、MPEG、3GP、ASF、MKV、M3U8
    - 音频文件：MP3、OGG、WAV、WMA、APE、FLAC、AAC、AC3、MMF、AMR、M4A、M4R、WV、MP2
    
    若上传格式为音频文件，则不支持转码、添加水印和字幕。
  --upload_metadatas.[N].auto_encrypt
    optional    integer    body    是否自动加密。
    
    取值如下：
    - 0：表示不加密。
    - 1：表示需要加密。
    
    默认值：0。若设置为需要加密，则必须配置转码模板，且转码的输出格式是HLS。
  --upload_metadatas.[N].auto_preheat
    optional    integer    body    是否自动预热到CDN。
    
    取值如下：
    - 0：表示不自动预热。
    - 1：表示自动预热。
    
    默认值：0。
  --upload_metadatas.[N].auto_publish
    optional    integer    body    是否自动发布。
    
    取值如下：
    - 0：表示不自动发布。
    - 1：表示自动发布。
    
    默认值：1。
  --upload_metadatas.[N].category_id
    optional    integer    body    媒资分类ID。
    
    您可以调用[创建媒资分类](https://support.huaweicloud.com/api-vod/vod_04_0028.html)接口或在点播控制台的[分类设置](https://support.huaweicloud.com/usermanual-vod/vod010006.html)中创建对应的媒资分类，并获取分类ID。
    
    > 若不设置或者设置为-1，则上传的音视频归类到系统预置的“其它”分类中。
  --upload_metadatas.[N].description
    optional    string    body    视频描述，长度不超过1024个字节。
  --upload_metadatas.[N].review.interval
    optional    integer    body    截图检测时间间隔，取值范围为[0,100]，该参数在请求参数中忽略。
  --upload_metadatas.[N].review.politics
    optional    integer    body    鉴政内容检测置信度，取值范围为[0,100]，该参数在请求参数中忽略。 置信度越高，说明审核结果越可信。未开启或设置为0时，表示未进行此项检测。
  --upload_metadatas.[N].review.porn
    optional    integer    body    鉴黄内容的检测置信度，取值范围为[0,100]，该参数在请求参数中忽略。 置信度越高，说明审核结果越可信。未开启或设置为0时，表示未进行此项检测。
  --upload_metadatas.[N].review.template_id
    optional    string    body    审核模板ID。您可以在视频点播控制台配置审核模板后获取，具体请参见[审核设置](https://support.huaweicloud.com/usermanual-vod/vod_01_0057.html)。
  --upload_metadatas.[N].review.terrorism
    optional    integer    body    鉴恐内容的检测置信度，取值范围为[0,100]，该参数在请求参数中忽略。 置信度越高，说明审核结果越可信。未开启或设置为0时，表示未进行此项检测。
  --upload_metadatas.[N].tags
    optional    string    body    视频标签。
    
    单个标签不超过16个字节，最多不超过16个标签。
    
    多个用逗号分隔，UTF8编码。
  --upload_metadatas.[N].template_group_name
    optional    string    body    转码模板组名称。
    
    若不为空，则使用指定的转码模板对上传的音视频进行转码，您可以在视频点播控制台配置转码模板，具体请参见[转码设置](https://support.huaweicloud.com/usermanual-vod/vod_01_0072.html)。
    
    >若同时设置了“**template_group_name**”和“**workflow_name**”字段，则“**template_group_name**”字段生效。
  --upload_metadatas.[N].thumbnail.aspect_ratio
    optional    integer    body    纵横比，图像缩放方式。
    
    取值如下：
    - 0：自适应（保持原有宽高比）。
    - 1：16:9。
    
    默认值：0。
  --upload_metadatas.[N].thumbnail.cover_position
    optional    integer    body    该值表示指定第几张截图作为封面。
    
    默认值：1。
  --upload_metadatas.[N].thumbnail.dots.[N]
    optional    array<integer>    body    **type**取值为dots时必填。指定时间截图时的时间点数组。
  --upload_metadatas.[N].thumbnail.format
    optional    integer    body    截图文件格式。
    
    取值如下：
    - 1：jpg。
    
    默认值：1 。
  --upload_metadatas.[N].thumbnail.max_length
    optional    integer    body    截图最长边的尺寸。
    
    单位：像素。
    
    宽边尺寸按照该尺寸与原始视频像素等比缩放计算。
  --upload_metadatas.[N].thumbnail.quantity
    optional    integer    body    **type**取值为quantity时必填。 按照指定张数，根据视频时长等分视频截图。
    取值范围：[1,10]之间的整数。
  --upload_metadatas.[N].thumbnail.quantity_time
    optional    integer    body    **type**取值为quantity时选填。 按照指定时间间隔取指定张数截图。
    取值范围：[0,2147483647]之间的整数。
  --upload_metadatas.[N].thumbnail.time
    optional    integer    body    根据时间间隔采样时的时间间隔值。单位：秒。
    **type**取值为time时。
    默认值：12
    取值范围：[0,100]之间的整数。
  --upload_metadatas.[N].thumbnail.type
    optional    string    body    截图类型。
    
    取值如下：
    - time：每次进行截图的间隔时间。
    - dots: 按照指定的时间点截图。
    - quantity： 按照指定张数，根据视频时长等分视频截图。
  --upload_metadatas.[N].workflow_name
    optional    string    body    工作流名称。
    
    若不为空，则使用指定的工作流对上传的音视频进行处理，您可以在视频点播控制台配置工作流，具体请参见[工作流设置](https://support.huaweicloud.com/usermanual-vod/vod010041.html)。
```

## 请求示例

1. 执行 `hcloud VOD UploadMetaDataByUrl --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD UploadMetaDataByUrl --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "upload_metadatas": [
      {
        "auto_encrypt": 1,
        "auto_preheat": 1,
        "auto_publish": 1,
        "category_id": 1,
        "description": "value",
        "review": {
          "interval": 1,
          "politics": 1,
          "porn": 1,
          "template_id": "value",
          "terrorism": 1
        },
        "tags": "value",
        "template_group_name": "value",
        "thumbnail": {
          "aspect_ratio": 1,
          "cover_position": 1,
          "dots": [
            {}
          ],
          "format": 1,
          "max_length": 1,
          "quantity": 1,
          "quantity_time": 1,
          "time": 1,
          "type": "value"
        },
        "title": "value",
        "url": "value",
        "video_type": "value",
        "workflow_name": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD UploadMetaDataByUrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  upload_assets.[N].url
    string    媒资所在url
  upload_assets.[N].asset_id
    string    新创建媒资的媒资id
  upload_assets.[N].error_code
    string    错误码。
  upload_assets.[N].error_msg
    string    错误描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "upload_assets": [
    {
      "asset_id": "f488337c31c8e4622f1590735b134c65",
      "error_code": null,
      "error_msg": null,
      "url": "https://mpc-test.obs.cn-north-4.myhuaweicloud.com/Avatar_480P.mp4"
    },
    {
      "asset_id": "f488337c31c8e4622f1590525b134c65",
      "error_code": null,
      "error_msg": null,
      "url": "https://mpc-test.obs.cn-north-4.myhuaweicloud.com/Avatar_720.mp4"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10003",
  "error_msg": "The specified key does not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
