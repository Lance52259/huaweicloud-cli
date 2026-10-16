# UpdateAsset

媒资创建后，单独上传封面、更新视频文件或更新已有封面。

如果是更新视频文件，更新完后要通过[确认媒资上传](https://support.huaweicloud.com/api-vod/vod_04_0198.html)接口通知点播服务。

如果是更新封面或单独上传封面，则不需通知。

更新视频可以使用分段上传，具体方式可以参考[示例2：媒资分段上传（20M以上）](https://support.huaweicloud.com/api-vod/vod_04_0216.html)。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/asset`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --asset_id
    required    string    body    媒资ID。
  --cover_id
    optional    integer    body    封面ID。
    
    取值范围：[0,7]。
    
    当前只支持一张封面，只能设置为0。
  --cover_md5
    optional    string    body    封面文件的MD5值。
  --cover_type
    optional    string    body    封面图片格式类型。
    
    取值如下：
    - JPG
    - PNG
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
  --video_md5
    optional    string    body    视频文件MD5值。
    
    建议参考[媒资上传和更新](https://support.huaweicloud.com/api-vod/vod_04_0212.html)生成对应的MD5值。
  --video_name
    optional    string    body    视频文件名。
    
    文件名后缀为可选。
  --video_type
    optional    string    body    视频文件类型。
    取值为MP4、TS、MOV、MXF、MPG、FLV、WMV、AVI、M4V、F4V、MPEG、3GP、ASF、MKV
```

## 请求示例

1. 执行 `hcloud VOD UpdateAsset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD UpdateAsset --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_id": "value",
    "cover_id": 1,
    "cover_md5": "value",
    "cover_type": "value",
    "subtitles": [
      {
        "description": "value",
        "id": 1,
        "language": "value",
        "md5": "value",
        "name": "value",
        "type": "value"
      }
    ],
    "video_md5": "value",
    "video_name": "value",
    "video_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD UpdateAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  asset_id
    string    媒资ID。
  video_upload_url
    string    视频上传地址。
    
    用于客户端上传不超过20MB的小视频文件（<=20MB）。该URL中携带了临时授权信息，当文件大于20MB时，需要采用分段方式上传。
    
    >
    您可以使用PUT请求向“**video_upload_url**”中上传视频文件。其中，“**Content-Type**”需要根据上传的视频文件类型进行设置，如下所示：视频文件：video/视频格式，如：“video/mp4”。
  cover_upload_url
    string    封面上传地址，用于上传封面文件。
    
    >
    您可以使用PUT请求向“**cover_upload_url**”中上传封面图片。其中，“**Content-Type**”需要根据上传的封面文件类型进行设置，如下所示：图片文件：image/图片格式，如：“image/png”。
  subtitle_upload_urls.[N]
    array<string>    字幕上传地址，用于上传字幕。
    
    >
    您可以使用PUT请求向“**subtitle_upload_urls**”中上传字幕文件。其中，“**Content-Type**”需要根据上传的字幕文件类型进行设置，如下所示：字幕文件：application/octet-stream。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_id": "f488337c31c8e4622f1590735b134c65",
  "cover_upload_url": "https://obs.cn-north-4.myhuaweicloud.com:443/obs-vod-1/%7Bproject_id%7D/f488337c31c8e4622f1590735b134c65/cover/Cover0.jpg?AWSAccessKeyId=CBN2JOVSQVVUREU0RCSN\u0026Expires=1518148410\u0026Signature=DVwzU6ejlKlSdAbwFXaSy67JpuA%3D",
  "subtitle_upload_urls": [
    "https://obs-vod-1.obs.cn-north-4.myhuaweicloud.com:443/14ce1d4437164aba8b364ce15866154e/53a018d2dc53ca07eb5a07a839205c9d/subtitle/1.srt?AWSAccessKeyId=CBN2JOVSQVVUREU0RCSN\u0026amp;Expires=1534760131\u0026amp;Signature=twZPabMSf%2FO%2B2H3mpo3Gsqk1uIo%3D"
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
