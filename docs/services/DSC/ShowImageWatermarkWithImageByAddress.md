# ShowImageWatermarkWithImageByAddress

对指定存储地址信息（目前支持华为云OBS）的已嵌入图片暗水印的图片提取图片暗水印，提取出的水印图片将存放在用户指定的位置（目前支持华为云OBS），支持的图片格式为：*.jpg, *.jpeg, *.jpe, *.png, *.bmp, *.dib, *.rle, *.tiff, *.tif, *.ppm, *.webp, *.tga, *.tpic, *.gif。

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/image-address/watermark/extract-image`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_watermark
    required    string    body    提取出来的水印图片存放地址，格式要求同src_file。
  --region_id
    required    string    body    项目所在region的id，如：xx-xx-1。
  --src_file
    required    string    body    待提取图片暗水印的图片地址，当前只支持华为云OBS对象，格式为 **obs://bucket/object** ，其中bucket为和当前项目处于同一区域的OBS桶名称，object为对象全路径名。例如：**obs://hwbucket/hwinfo/hw.png**，其中obs://表示OBS存储，hwbucket为桶名，hwinfo/hw.png为对象全路径名。
```

## 请求示例

```bash
hcloud DSC ShowImageWatermarkWithImageByAddress --cli-profile=profileName --project_id=value --image_watermark=value --region_id=value --src_file=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  region_id
    string    当前项目所在region的id，如：xx-xx-1。
  image_watermark
    string    提取出的水印图片存放地址，当前只支持华为云OBS对象，格式为 **obs://bucket/object** ，其中bucket为和当前项目处于同一区域的OBS桶名称，object为对象全路径名。例如：**obs://hwbucket/hwinfo/hw.png**，其中obs://表示OBS存储，hwbucket为桶名，hwinfo/hw.png为对象全路径名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "image_watermark": "obs://hwbucket/watermarkfile/mark.png",
  "region_id": "xx-xx-1"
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
