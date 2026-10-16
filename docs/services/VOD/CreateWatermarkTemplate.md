# CreateWatermarkTemplate

创建水印模板。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/template/watermark`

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
    required    string    body    水印模板名称。
  --type
    required    string    body    水印图片格式类型。
  --dx
    optional    string    body    水印图片相对输出视频的水平偏移量，默认值是0。
  --dy
    optional    string    body    水印图片相对输出视频的垂直偏移量，默认值是0。
  --height
    optional    string    body    水印图片高。
  --image_process
    optional    string    body    type设置为Image时有效。
    
    目前包括：
    - Original：只做简单缩放，不做其他处理
    - Transparent：图片底色透明
    - Grayed：彩色图片变灰
  --md5
    optional    string    body    水印图片MD5值。
  --position
    optional    string    body    水印的位置。
  --timeline_duration
    optional    string    body    水印持续时间，与"timeline_start"配合使用。
    取值范围:(0,END-开始时间]。"END"表示视频结束时间。
    单位:秒。
    默认:END。
  --timeline_start
    optional    string    body    水印开始时间，与"timeline_duration"配合使用。
    取值范围:[0, END)。"END"表示视频结束时间。
    单位:秒。
  --watermark_type
    optional    string    body    水印类型，当前只支持Image（图片水印）。
  --width
    optional    string    body    水印图片宽。
```

## 请求示例

1. 执行 `hcloud VOD CreateWatermarkTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD CreateWatermarkTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dx": "value",
    "dy": "value",
    "height": "value",
    "image_process": "value",
    "md5": "value",
    "name": "value",
    "position": "value",
    "timeline_duration": "value",
    "timeline_start": "value",
    "type": "value",
    "watermark_type": "value",
    "width": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD CreateWatermarkTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    水印配置模板id<br/>
  upload_url
    string    水印图片上传地址<br/>
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "a52ba84366abebb4c4614e1b16973549",
  "upload_url": "https://vod-bucket-26-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/05ab5cef408026f22f62c018de60cf2e/a52ba84366abebb4c4614e1b16973549/watermark.png?AWSAccessKeyId=MZH0LUL329N1SSXNB3S4\u0026Expires=1625479312\u0026Signature=eF9ERWN5QwuZFUfPdoddHW64Vro%3D"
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
