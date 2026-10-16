# CreateImageWatermark

对图片嵌入文字暗水印或者图片暗水印，用户以formData的格式传入待加水印图片和水印相关信息，DSC服务对图片加完水印后返回给用户已嵌入水印的图片二进制流，目前支持的图片格式为：*.jpg, *.jpeg, *.jpe, *.png, *.bmp, *.dib, *.rle, *.tiff, *.tif, *.ppm, *.webp, *.tga, *.tpic, *.gif。

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/image/watermark/embed`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file
    required    file    formData    要添加水印的图片文件，添加的图片短边尺寸需要超过512像素。
  --blind_watermark
    optional    string    formData    待嵌入的文字暗水印内容，长度不超过32个字符。当前仅支持数字及英文大小写。与图片暗水印image_watermark二选一填充。
  --image_watermark
    optional    file    formData    待嵌入的图片暗水印文件，与文字暗水印 blind_watermark 二选一填充。
```

## 请求示例

1. 执行 `hcloud DSC CreateImageWatermark --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC CreateImageWatermark --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "blind_watermark": "value",
    "file": "path/to/file",
    "image_watermark": "path/to/file"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC CreateImageWatermark --cli-profile=profileName --cli-jsonInput=request.json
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
"{\"Watermarked image\"}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DSC.00000007",
  "error_msg": "File format error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
