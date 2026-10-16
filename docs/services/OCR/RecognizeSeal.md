# RecognizeSeal

检测和识别合同文件或常用票据中的印章，并可擦除和提取图片中的印章，通过JSON格式返回印章检测、识别、擦除和提取的结果。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/seal`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。OCR支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。
    获取方法：进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用OCR服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用OCR服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用OCR服务，账单的企业项目会被分类到"default"中。
  --data
    optional    string    body    该参数与url二选一。
    
    图片的Base64编码，要求单个图片、PDF文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最短边不小于15px，最长边不超过8192px。支持JPEG、JPG、PNG、BMP、GIF、TIFF、WEBP、PCX、ICO、PSD、PDF格式。
    图片Base64编码示例如/9j/4AAQSkZJRgABAg...，带有多余前缀会产生The image format is not supported报错。
  --pdf_page_number
    optional    integer    body    指定PDF页码识别。传入该参数时，则识别指定页码的内容。如果不传该参数，则默认识别第1页。
  --return_erased_seal_image
    optional    boolean    body    是否返回印章擦除后的base64编码图片，可选值包括：
    - true：返回印章擦除后的图片base64编码
    - false：不返回印章擦除后的图片base64编码
    
    如果无该参数，系统默认不返回印章擦除后的图片。如果输入参数不是Boolean类型，则会报非法参数错误。
  --return_seal_image
    optional    boolean    body    是否返回提取的印章base64编码图片，可选值如下所示：
    - true：返回提取的印章图片base64编码
    - false：不返回提取的印章图片base64编码
    
    如果无该参数，系统默认不返回印章擦除后的图片。如果输入参数不是Boolean类型，则会报非法参数错误。
  --url
    optional    string    body    与data二选一。
    
    单个图片、PDF文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最短边不小于15px，最长边不超过8192px。支持JPEG、JPG、PNG、BMP、GIF、TIFF、WEBP、PCX、ICO、PSD、PDF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeSeal --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeSeal --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data": "value",
    "pdf_page_number": 1,
    "return_erased_seal_image": true,
    "return_seal_image": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeSeal --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.seal_list.[N].type
    string    印章类型，当前支持circle（圆形章）、ellipse（椭圆章）、rectangle（方形章）、triangle（三角章）、rhombus（菱形章）五种。
  result.seal_list.[N].seal_image
    string    提取的单个印章base64编码图片。
  result.seal_list.[N].confidence
    number    印章位置的置信度。
  result.seal_list.[N].location.[N].[N]
    array<integer>    印章位置信息。
  result.seal_list.[N].words_block_list.[N].words
    string    印章文本块。
  result.seal_list.[N].words_block_list.[N].words_confidence
    number    印章文本块的置信度。
  result.erased_seal_image
    string    在输入图片基础上进行印章擦除后的base64编码图片。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "erased_seal_image": "/9j/4AAQSkZJRgABAQAAAQABAA36K...",
    "seal_list": [
      {
        "confidence": 0.9834,
        "location": [
          [
            262,
            321
          ],
          [
            447,
            321
          ],
          [
            447,
            507
          ],
          [
            262,
            507
          ]
        ],
        "seal_image": "/9j/4AAQSkZJRgABAQAAAQABAAD...",
        "type": "circle",
        "words_block_list": [
          {
            "words": "1100000256848",
            "words_confidence": 0.9269
          },
          {
            "words": "中国建材集团有限公司",
            "words_confidence": 0.9999
          }
        ]
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "result": {
    "error_code": "AIS.0103",
    "error_msg": "The image size does not meet the requirements."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
