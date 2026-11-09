# CreateAssetByFileUpload

调用该接口创建媒资时，需要将对应的媒资文件上传到点播服务的OBS桶中。

若上传的单媒资文件大小小于20M，则可以直接用PUT方法对该接口返回的地址进行上传。具体使用方法请参考[示例1：媒资上传（20M以下）](https://support.huaweicloud.com/api-vod/vod_04_0195.html)。

若上传的单个媒资大小大于20M，则需要进行二进制流分割后上传，该接口的具体使用方法请参考[示例2：媒资分段上传（20M以上）](https://support.huaweicloud.com/api-vod/vod_04_0216.html)。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/asset`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --title
    required    string    body    媒资标题，长度不超过128个字节，UTF-8编码。
  --video_name
    required    string    body    音视频文件名，长度不超过128个字节。
    
    文件名后缀可选。
  --video_type
    required    string    body    上传音视频文件的格式。
    
    取值如下：
    - 视频文件：MP4、TS、MOV、MXF、MPG、FLV、WMV、AVI、M4V、F4V、MPEG、3GP、ASF、MKV、HLS
    - 音频文件：MP3、OGG、WAV、WMA、APE、FLAC、AAC、AC3、MMF、AMR、M4A、M4R、WV、MP2
    
    若上传格式为音频文件，则不支持转码、添加水印和字幕。
  --auto_encrypt
    optional    integer    body    是否自动加密。
    
    取值如下：
    - 0：表示不加密。
    - 1：表示需要加密。
    
    默认值：0。
    
    加密与转码必须要一起进行，当需要加密时，转码参数不能为空，且转码输出格式必须要为HLS。
  --auto_preheat
    optional    string    body    是否自动预热到CDN。
    
    取值如下：
    - 0：表示不自动预热。
    - 1：表示自动预热。
    
    默认值：0。
  --auto_publish
    optional    integer    body    是否自动发布。
    
    取值如下：
    - 0：表示不自动发布。
    - 1：表示自动发布。
    
    默认值：1。
  --category_id
    optional    integer    body    媒资分类ID。
    
    您可以调用[创建媒资分类](https://support.huaweicloud.com/api-vod/vod_04_0028.html)接口或在点播控制台的[分类设置](https://support.huaweicloud.com/usermanual-vod/vod010006.html)中创建对应的媒资分类，并获取分类ID。
    
    > 若不设置或者设置为-1，则上传的音视频归类到系统预置的“其它”分类中。
  --cover_md5
    optional    string    body    封面文件MD5值
  --cover_type
    optional    string    body    封面图片文件类型。
    
    取值如下：
    - JPG
    - PNG
    
    上传后的封面名称是固定的，后缀名为封面类型缩写。例如cover0.jpg，cover1.png
    若不指定类型，则封面文件无后缀名。
    
    > 如果设置了图片格式，则不会执行首帧截图作为封面动作，需自行上传封面。
  --description
    optional    string    body    视频描述，长度不超过1024个字节。
  --review.interval
    optional    integer    body    截图检测时间间隔，取值范围为[0,100]，该参数在请求参数中忽略。
  --review.politics
    optional    integer    body    鉴政内容检测置信度，取值范围为[0,100]，该参数在请求参数中忽略。 置信度越高，说明审核结果越可信。未开启或设置为0时，表示未进行此项检测。
  --review.porn
    optional    integer    body    鉴黄内容的检测置信度，取值范围为[0,100]，该参数在请求参数中忽略。 置信度越高，说明审核结果越可信。未开启或设置为0时，表示未进行此项检测。
  --review.template_id
    optional    string    body    审核模板ID。您可以在视频点播控制台配置审核模板后获取，具体请参见[审核设置](https://support.huaweicloud.com/usermanual-vod/vod_01_0057.html)。
  --review.terrorism
    optional    integer    body    鉴恐内容的检测置信度，取值范围为[0,100]，该参数在请求参数中忽略。 置信度越高，说明审核结果越可信。未开启或设置为0时，表示未进行此项检测。
  --subtitles.[N].description
    optional    string    body    字幕描述。
  --subtitles.[N].id
    optional    integer    body    字幕id。
    
    取值范围：[1,8]。
  --subtitles.[N].language
    optional    string    body    字幕语言类型。
    
    取值如下：
    - CN：表示中文字幕。
    - EN：表示英文字幕。
  --subtitles.[N].md5
    optional    string    body    字幕文件的MD5值。
  --subtitles.[N].name
    optional    string    body    subtitle name
  --subtitles.[N].type
    optional    string    body    字幕文件类型，目前暂只支持“SRT”。
  --tags
    optional    string    body    视频标签。
    
    单个标签不超过16个字节，最多不超过16个标签。
    
    多个用逗号分隔，UTF8编码。
  --template_group_name
    optional    string    body    转码模板组名称。
    
    若不为空，则使用指定的转码模板对上传的音视频进行转码，您可以在视频点播控制台配置转码模板，具体请参见[转码设置](https://support.huaweicloud.com/usermanual-vod/vod_01_0072.html)。
    
    >
    若同时设置了“**template_group_name**”和“**workflow_name**”字段，则“**template_group_name**”字段生效。
  --thumbnail.aspect_ratio
    optional    integer    body    纵横比，图像缩放方式。
    
    取值如下：
    - 0：自适应（保持原有宽高比）。
    - 1：16:9。
    
    默认值：0。
  --thumbnail.cover_position
    optional    integer    body    该值表示指定第几张截图作为封面。
    
    默认值：1。
  --thumbnail.dots.[N]
    optional    array<integer>    body    **type**取值为dots时必填。指定时间截图时的时间点数组。
  --thumbnail.format
    optional    integer    body    截图文件格式。
    
    取值如下：
    - 1：jpg。
    
    默认值：1 。
  --thumbnail.max_length
    optional    integer    body    截图最长边的尺寸。
    
    单位：像素。
    
    宽边尺寸按照该尺寸与原始视频像素等比缩放计算。
  --thumbnail.quantity
    optional    integer    body    **type**取值为quantity时必填。 按照指定张数，根据视频时长等分视频截图。
    取值范围：[1,10]之间的整数。
  --thumbnail.quantity_time
    optional    integer    body    **type**取值为quantity时选填。 按照指定时间间隔取指定张数截图。
    取值范围：[0,2147483647]之间的整数。
  --thumbnail.time
    optional    integer    body    根据时间间隔采样时的时间间隔值。单位：秒。
    **type**取值为time时。
    默认值：12
    取值范围：[0,100]之间的整数。
  --thumbnail.type
    optional    string    body    截图类型。
    
    取值如下：
    - time：每次进行截图的间隔时间。
    - dots: 按照指定的时间点截图。
    - quantity： 按照指定张数，根据视频时长等分视频截图。
  --video_md5
    optional    string    body    视频文件MD5值。
    
    建议参考[媒资上传和更新](https://support.huaweicloud.com/api-vod/vod_04_0212.html)生成对应的MD5值。
  --workflow_name
    optional    string    body    工作流名称。
    
    若不为空，则使用指定的工作流对上传的音视频进行处理，您可以在视频点播控制台配置工作流，具体请参见[工作流设置](https://support.huaweicloud.com/usermanual-vod/vod010041.html)。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VOD CreateAssetByFileUpload --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD CreateAssetByFileUpload --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_encrypt": 0,
    "auto_preheat": "integer",
    "auto_publish": "integer",
    "category_id": "integer",
    "cover_md5": "string",
    "cover_type": "JPG",
    "description": "string",
    "review": {
      "interval": 0,
      "politics": 0,
      "porn": 0,
      "template_id": "string",
      "terrorism": 0
    },
    "subtitles": [
      {
        "description": "string",
        "id": 0,
        "language": "CN",
        "md5": "string",
        "name": "string",
        "type": "SRT"
      }
    ],
    "tags": "string",
    "template_group_name": "string",
    "thumbnail": {
      "aspect_ratio": 0,
      "cover_position": 0,
      "dots": [
        {}
      ],
      "format": 0,
      "max_length": 0,
      "quantity": 0,
      "quantity_time": 0,
      "time": 0,
      "type": "time"
    },
    "title": "string",
    "video_md5": "string",
    "video_name": "string",
    "video_type": "string",
    "workflow_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VOD CreateAssetByFileUpload --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  asset_id
    string    媒体ID
  video_upload_url
    string    视频上传URL
  cover_upload_url
    string    封面上传地址
  subtitle_upload_urls.[N]
    array<string>    字幕文件上传url数组
  target.bucket
    string    OBS的bucket名称。
  target.location
    string    桶所在的区域名， 如“华北-北京四”的区域名为“cn-north-4”，创建的桶所在区域必须和点播服务所在区域保持一致。
  target.object
    string    文件的存储路径。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_id": "f488337c31c8e4622f1590735b134c65",
  "cover_upload_url": "https://obs.cn-north-4.myhuaweicloud.com:443/obs-vod-1/%7Bproject_id%7D/f488337c31c8e4622f1590735b134c65/cover/Cover0.jpg?AWSAccessKeyId=CBN2JOVSQVVUREU0RCSN\u0026Expires=1518147619\u0026Signature=eVoLA54Qi6cG9vZbS3fuaIw1RDQ%3D",
  "subtitle_upload_urls": [
    "https://obs-vod-1.obs.cn-north-4.myhuaweicloud.com:443/14ce1d4437164aba8b364ce15866154e/53a018d2dc53ca07eb5a07a839205c9d/subtitle/1.srt?AWSAccessKeyId=CBN2JOVSQVVUREU0RCSN\u0026Expires=1534760131\u0026Signature=twZPabMSf%2FO%2B2H3mpo3Gsqk1uIo%3D"
  ],
  "target": {
    "bucket": "obs-vod-1",
    "location": "cn-north-4",
    "object": "093bb6b6c4fc460ab90a40d8b821dda3/a2053aef99725711dad3e02dc6cd5f89/0a9b70035b78b8a19c6d9e7c2693d93c.mp4"
  },
  "video_upload_url": "https://obs.cn-north-4.myhuaweicloud.com:443/obs-vod-1/%7Bproject_id%7D/f488337c31c8e4622f1590735b134c65/Avatar_480P.mp4?AWSAccessKeyId=CBN2JOVSQVVUREU0RCSN\u0026Expires=1518147618\u0026Signature=kZYh0hEos2VJhjjdHC2zVAHGyXA%3D"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "VOD.10064",
  "error_msg": "Media asset classification does not exist, please check."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
