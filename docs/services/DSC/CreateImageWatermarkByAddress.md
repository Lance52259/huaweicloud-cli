# CreateImageWatermarkByAddress

对指定存储地址信息（目前支持华为云OBS）的图片嵌入文字暗水印或者图片暗水印，已嵌入的水印的图片将存放在用户指定的位置（目前支持华为云OBS），支持的图片格式为：*.jpg, *.jpeg, *.jpe, *.png, *.bmp, *.dib, *.rle, *.tiff, *.tif, *.ppm, *.webp, *.tga, *.tpic, *.gif。

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/image-address/watermark/embed`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region_id
    required    string    body    当前项目所在region的id，如：xx-xx-1。
  --src_file
    required    string    body    待加暗水印的图片地址，当前只支持华为云OBS文件，格式为 **obs://bucket/object** ，其中bucket为和当前项目处于同一区域的OBS桶名称，object为对象全路径名。例如：**obs://hwbucket/hwinfo/hw.png**，其中obs://表示OBS存储，hwbucket为桶名，hwinfo/hw.png为对象全路径名。
  --blind_watermark
    optional    string    body    待嵌入的文字暗水印内容，长度不超过32个字符。当前仅支持数字及英文大小写。与图片暗水印image_watermark二选一。
  --dst_file
    optional    string    body    添加水印后的图片存放的地址，格式要求同src_file字段，不设置时，默认取src_file的值，即添加水印后覆盖原文件。
  --image_watermark
    optional    string    body    待嵌入的图片暗水印地址，格式要求同src_file字段，与文字暗水印 blind_watermark 二选一，都填写时，生效image_watermark。
```

## 请求示例

1. 执行 `hcloud DSC CreateImageWatermarkByAddress --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC CreateImageWatermarkByAddress --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "blind_watermark": "value",
    "dst_file": "value",
    "image_watermark": "value",
    "region_id": "value",
    "src_file": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC CreateImageWatermarkByAddress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  region_id
    string    当前项目所在region的id，如：xx-xx-1。
  watermarked_file
    string    添加水印后的OBS图片地址，当前只支持华为云OBS文件，格式为 **obs://bucket/object** ，其中bucket为和当前项目处于同一区域的OBS桶名称，object为对象全路径名。例如：**obs://hwbucket/hwinfo/hw.png**，其中obs://表示OBS存储，hwbucket为桶名，hwinfo/hw.png为对象全路径名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "region_id": "xx-xx-1",
  "watermarked_file": "obs://hwbucket/test.png"
}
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
