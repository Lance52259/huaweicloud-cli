# ShowImageWatermark

对已嵌入文字暗水印的图片进行水印提取，用户以formData的格式传入待提取水印的图片，DSC服务以JSON的格式返回从图片里提取的出的文字暗水印。目前支持的图片格式为：*.jpg, *.jpeg, *.jpe, *.png, *.bmp, *.dib, *.rle, *.tiff, *.tif, *.ppm, *.webp, *.tga, *.tpic, *.gif。

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/image/watermark/extract`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file
    required    file    formData    待提取暗水印的图片文件。
  --mark_len
    optional    string    formData    指定待提取水印的长度，mark_len长度大于0，小于32。设置后可以提升水印提取性能
```

## 请求示例

1. 执行 `hcloud DSC ShowImageWatermark --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC ShowImageWatermark --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file",
    "mark_len": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC ShowImageWatermark --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  watermark
    string    暗水印内容，长度不超过32个字节
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "watermark": "mark!"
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
