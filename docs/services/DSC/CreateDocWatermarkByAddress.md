# CreateDocWatermarkByAddress

对WORD(.docx)，PPT(.pptx)，EXCEL(.xlsx)，PDF(.pdf)*类型的文档嵌入文字暗水印、文字明水印或者图片明水印，用户传入待加水印的文档地址（目前支持OBS)和水印相关信息，DSC服务对文档加完水印后返回给用户已嵌入水印的文档的存放地址。

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/doc-address/watermark/embed`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --doc_type
    required    string    body    待嵌入水印的文档类型。
  --region_id
    required    string    body    项目所在region的id，如：xx-xx-1。
  --src_file
    required    string    body    待添加水印的文档地址，当前只支持华为云OBS对象，格式为 **obs://bucket/object** ，其中bucket为和当前项目处于同一区域的OBS桶名称，object为对象全路径名。例如：**obs://hwbucket/hwinfo/hw.png**，其中obs://表示OBS存储，hwbucket为桶名，hwinfo/hw.png为对象全路径名。
  --blind_watermark
    optional    string    body    暗文字水印内容，与“visible_watermark”字段至少有一个不为空
  --dst_file
    optional    string    body    添加水印后的文档存放地址，格式和要求同src_file字段，不设置时，默认取src_file的值，即添加水印后覆盖原文件。
  --file_password
    optional    string    body    待加水印文件有密码时，读取文件的密码， 最大支持长度256。如果Office文档有读密码或域控的权限密码，请输入读密码，或者有读权限的域控密码。
  --front
    optional    integer    body    明水印字体大小，取值为[1,100]，默认值50
  --image_mark
    optional    string    body    待嵌入的图形明水印文件的地址,  字段格式要求同src_file字段，图形文件的格式必须为“png”或“jpg”，否则返回参数错误；图像文件大小不超过1MB
  --marked_file_password
    optional    string    body    添加水印后给文件设置密码， 最大支持长度256。默认不加文档密码。
  --opacity
    optional    number    body    明水印的透明度，取值[0,1]，默认值为0.3；
  --readonly_password
    optional    string    body    添加水印后给文件设置只读密码， 最大支持长度256。默认不加只读密码。
  --rotation
    optional    integer    body    明水印旋转角度，逆时针方向，取值为[0,90]，默认值45。
  --visible_type
    optional    string    body    该字段控制明水印嵌入文字还是图片。默认为**TEXT**类型，需填写visible_watermark字段设置明文字水印； 当该字段为**IMAGE**时，需填写image_watermark字段设置水印图片地址此时 ，“visible_watermark”，“font_size”，“rotation”和“opacity”字段无效。
  --visible_watermark
    optional    string    body    明文字水印内容，与暗水印“blind_watermark”字段至少有一个不为空。
```

## 请求示例

1. 执行 `hcloud DSC CreateDocWatermarkByAddress --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC CreateDocWatermarkByAddress --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "blind_watermark": "value",
    "doc_type": "value",
    "dst_file": "value",
    "file_password": "value",
    "front": 1,
    "image_mark": "value",
    "marked_file_password": "value",
    "opacity": 1,
    "readonly_password": "value",
    "region_id": "value",
    "rotation": 1,
    "src_file": "value",
    "visible_type": "value",
    "visible_watermark": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC CreateDocWatermarkByAddress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  region_id
    string    当前项目所在region的id，如：xx-xx-1。
  watermarked_file
    string    添加水印后的文档地址，当前只支持华为云OBS对象，格式为 **obs://bucket/object** ，其中bucket为和当前项目处于同一区域的OBS桶名称，object为对象全路径名。例如：**obs://hwbucket/hwinfo/hw.doc**，其中obs://表示OBS存储，hwbucket为桶名，hwinfo/hw.doc为对象全路径名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "region_id": "xx-xx-1",
  "watermarked_file": "obs://hwbucket/hwinfo/hw.docx"
}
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
