# PublishAssetFromObs

若您在使用点播服务前，已经在OBS桶中存储了音视频文件，您可以使用该接口将存储在OBS桶中的音视频文件转存到点播服务中，使用点播服务的音视频管理功能。调用该接口前，您需要调用[桶授权](https://support.huaweicloud.com/api-vod/vod_04_0199.html)接口，将存储音视频文件的OBS桶授权给点播服务。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/asset/reproduction`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --input.bucket
    required    string    body    OBS的bucket名称。
  --input.location
    required    string    body    桶所在的区域名， 如“华北-北京四”的区域名为“cn-north-4”，创建的桶所在区域必须和点播服务所在区域保持一致。
  --input.object
    required    string    body    文件的存储路径。
  --title
    required    string    body    媒资标题，长度不超过128个字节，UTF-8编码。
  --video_type
    required    string    body    转存的音视频文件类型。
    
    取值如下：
    - 视频文件：MP4、TS、MOV、MXF、MPG、FLV、WMV、AVI、M4V、F4V、MPEG、3GP、ASF、MKV、HLS
    - 音频文件：MP3、OGG、WAV、WMA、APE、FLAC、AAC、AC3、MMF、AMR、M4A、M4R、WV、MP2
    
    若上传格式为音频文件，则不支持转码、添加水印和字幕。
    
    > 当**video_type**选择HLS时，**storage_mode**（存储模式）需选择存储在租户桶，且输出路径设置为和输入路径在同一个目录。
  --auto_encrypt
    optional    integer    body    是否自动加密。
    
    取值如下：
    - 0：表示不加密。
    - 1：表示需要加密。
    
    默认值：0。
    
    若设置为需要加密，则必须配置转码模板，且转码的输出格式是HLS。
  --auto_preheat
    optional    integer    body    是否自动预热到CDN。
    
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
  --description
    optional    string    body    视频描述，长度不超过1024个字节。
  --output_bucket
    optional    string    body    输出桶名，“**storage_mode**”为1时必选。
  --output_path
    optional    string    body    输出路径名，“**storage_mode**”为1时必选。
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
  --storage_mode
    optional    integer    body    存储模式。
    
    取值如下：
    - 0：表示视频拷贝到点播桶。
    - 1：表示视频存储在租户桶。
    
    默认值：0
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
  --workflow_name
    optional    string    body    工作流名称。
    
    若不为空，则使用指定的工作流对上传的音视频进行处理，您可以在视频点播控制台配置工作流，具体请参见[工作流设置](https://support.huaweicloud.com/usermanual-vod/vod010041.html)。
```

## 请求示例

1. 执行 `hcloud VOD PublishAssetFromObs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD PublishAssetFromObs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_encrypt": 1,
    "auto_preheat": 1,
    "auto_publish": 1,
    "category_id": 1,
    "description": "value",
    "input": {
      "bucket": "value",
      "location": "value",
      "object": "value"
    },
    "output_bucket": "value",
    "output_path": "value",
    "review": {
      "interval": 1,
      "politics": 1,
      "porn": 1,
      "template_id": "value",
      "terrorism": 1
    },
    "storage_mode": 1,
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
    "video_type": "value",
    "workflow_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD PublishAssetFromObs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  asset_id
    string    媒资ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_id": "f488337c31c8e4622f1590735b134c65"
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
