# CreateDocWatermark

对WORD(.docx)，PPT(.pptx)，EXCEL(.xlsx)，PDF(.pdf) 类型的文件嵌入文字暗水印、文字明水印或者图片明水印，用户以formData的格式传入待加水印的文件和水印相关信息，DSC服务给文件加完水印后返回给用户已嵌入水印的文件的二进制流。

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sdg/doc/watermark/embed`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --doc_type
    required    string    formData    要嵌入水印的文档类型
  --file
    required    file    formData    要添加水印的文档
  --blind_watermark
    optional    string    formData    暗水印内容，与“visible_watermark”字段至少有一个不为空
  --file_password
    optional    string    formData    输入文件有密码时，读取文件的密码， 最大支持长度256。如果Office文档有读密码或域控的权限密码，请输入读密码，或者有读权限的域控密码。
  --font_size
    optional    string    formData    明水印字体大小，取值为[1,100]，默认值50
  --image_mark
    optional    file    formData    图形水印的字节流。图形文件的格式必须为“png”或“jpg”，否则返回参数错误；图像文件大小不超过1MB；在分段的请求体“Content-Disposition”部分，参数“name”的值必须为“image_mark”。
  --marked_file_password
    optional    string    formData    添加水印后给文件设置密码， 最大支持长度256。默认不加文档密码。
  --opacity
    optional    string    formData    明水印的透明度，取值[0,1]，默认值为0.3；
  --readonly_password
    optional    string    formData    添加水印后给文件设置只读密码， 最大支持长度256。默认不加只读密码。
  --rotation
    optional    string    formData    明水印旋转角度，逆时针方向，取值为[0,90]，默认值45
  --visible_type
    optional    string    formData    该字段为空时，默认为**TEXT**类型。
    
    当该字段为**IMAGE**时:
    - 请求的表单中必须包含名为“image”的图像文件，图像格式必须为“png”或“jpg”，否则返回参数错误；
    - 图像文件大小不超过1MB；
    - “visible_watermark”，“font_size”，“rotation”和“opacity”字段无效。
  --visible_watermark
    optional    string    formData    明水印内容，与“blind_watermark”字段至少有一个不为空
```

## 请求示例

1. 执行 `hcloud DSC CreateDocWatermark --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC CreateDocWatermark --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "blind_watermark": "value",
    "doc_type": "value",
    "file": "path/to/file",
    "file_password": "value",
    "font_size": "value",
    "image_mark": "path/to/file",
    "marked_file_password": "value",
    "opacity": "value",
    "readonly_password": "value",
    "rotation": "value",
    "visible_type": "value",
    "visible_watermark": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC CreateDocWatermark --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\"Watermarked document\"}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DSC.00000007 ",
  "error_msg": "File format error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
