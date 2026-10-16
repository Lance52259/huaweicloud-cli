# RecognizeGeneralText

识别图片上的文字信息，返回识别的文字和坐标。支持扫描文件、电子文档、书籍、票据和表单等多种场景的文字识别。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section1)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/general-text`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。OCR支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。
    获取方法：[进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面,](tag:hc)[进入“[企业项目管理](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-1#/projects/list)”页面,](tag:hk)单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用OCR服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用OCR服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用OCR服务，账单的企业项目会被分类到"default"中。
  --character_mode
    optional    boolean    body    单字符模式开关。可选值包括：
    - true：打开单字符模式。
    - false：关闭单字符模式。
    
    未传入该参数时默认为false，即不返回单个文本行的单字符信息。
  --detect_direction
    optional    boolean    body    图片朝向检测开关，可选值包括：
    - true：打开检测图片朝向功能。
    - false：关闭检测图片朝向功能。
    
    > 说明：
    - 支持任意角度的图片朝向检测。未传入该参数时默认为false，即不检测图片朝向。
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片、PDF文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过30000px。图片分辨率不能大于1.6亿px。
    支持JPEG、JPG、PNG、BMP、GIF、TIFF、WEBP、PCX、ICO、PSD、PDF格式。
    
    图片文件Base64编码字符串，[点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)](tag:hc)[点击[这里](https://support.huaweicloud.com/intl/zh-cn/ocr_faq/ocr_01_0032.html)](tag:hk)查看详细获取方式。
  --language
    optional    string    body    语种选择，取值范围可参考表1中英文列。未传入该参数时默认为中英文识别模式。
    **表1* 语种选择说明
    | 英文 |     中文     |
    | :--: | :----------: |
    | auto | 自动语种分类 |
    |  ms  |    马来语    |
    |  uk  |   乌克兰语   |
    |  hi  |    印地语    |
    |  ru  |     俄语     |
    |  vi  |    越南语    |
    |  id  |    印尼语    |
    |  th  |     泰语     |
    |  zh  |    中英文    |
    |  ar  |   阿拉伯语   |
    |  de  |     德语     |
    |  la  |    拉丁语    |
    |  fr  |     法语     |
    |  it  |   意大利语   |
    |  es  |   西班牙语   |
    |  pt  |   葡萄牙语   |
    |  ro  |  罗马尼亚语  |
    |  pl  |    波兰语    |
    |  am  |  阿姆哈拉语  |
    |  ja  |     日语     |
    |  ko  |     韩语     |
    |  tr  |   土耳其语   |
    |  no  |   挪威语     |
    |  da  |   丹麦语     |
    |  sv  |   瑞典语     |
    |  km  |   柬埔寨语   |
    |  he  |   希伯来语   |
  --pdf_page_number
    optional    integer    body    指定PDF页码识别。传入该参数时，则识别指定页码的内容。如果不传该参数，则默认识别第1页。
  --quick_mode
    optional    boolean    body    快速模式开关，针对单行文字图片（要求图片只包含一行文字，且文字区域占比超过50%），打开时可以更快返回识别。可选值包括：
    - true：打开快速识别模式。
    - false：关闭快速识别模式。
    
    > 说明：
    - 未传入该参数时默认为false，即关闭快速模式。
  --return_markdown_result
    optional    boolean    body    返回文字块拼接结果开关。可选值包括：
    - true：打开返回文字块拼接结果开关。
    - false：关闭返回文字块拼接结果开关。
    未传入该参数时默认为false，即默认关闭返回文字块拼接结果开关。
  --single_orientation_mode
    optional    boolean    body    单朝向模式开关。可选值包括：
    - true：打开单朝向模式。
    - false：关闭单朝向模式。
    图片文字方向一致时，打开该开关可提升识别精度；图片文字方向不一致时，关闭该开关可支持多朝向文字识别。未传入该参数时默认为false，即默认图片中的文字朝向为多朝向。
  --url
    optional    string    body    与image二选一。
    
    单个图片、PDF文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过30000px。图片分辨率不能大于1.6亿px。
    支持JPEG、JPG、PNG、BMP、GIF、TIFF、WEBP、PCX、ICO、PSD、PDF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，[详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。](tag:hc)[详情参见[配置OBS访问权限](https://support.huaweicloud.com/intl/zh-cn/api-ocr/ocr_03_0132.html)。](tag:hk) 
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeGeneralText --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeGeneralText --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "character_mode": true,
    "detect_direction": true,
    "image": "value",
    "language": "value",
    "pdf_page_number": 1,
    "quick_mode": true,
    "return_markdown_result": true,
    "single_orientation_mode": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeGeneralText --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.direction
    number    图片朝向，仅当detect_direction为true时，该字段有效。返回图片逆时针旋转角度，值区间为[0， 359],保留四位小数。
    当detect_direction为false时，该字段值为 -1。
  result.words_block_count
    integer    识别文字块数目。
  result.words_block_list.[N].words
    string    文字块识别结果。
  result.words_block_list.[N].location.[N].[N]
    array<integer>    文字块的区域位置信息。
  result.words_block_list.[N].confidence
    number    文字块识别结果的置信度。
  result.words_block_list.[N].char_list.[N].char
    string    单字符识别结果。
  result.words_block_list.[N].char_list.[N].char_location.[N].[N]
    array<integer>    单字符的区域位置信息。
  result.words_block_list.[N].char_list.[N].char_confidence
    number    单字符识别结果的置信度。
  result.markdown_result
    string    所有文字块拼接的识别结果，同一行的文字块使用“\t”拼接，不同行的文字块使用“\n”拼接。
    当return_markdown_result为true时，返回该字段值，否则，不返回该字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "direction": 67.6506,
    "words_block_count": 1,
    "words_block_list": [
      {
        "char_list": [
          {
            "char": "文",
            "char_confidence": 0.9999,
            "char_location": [
              [
                517,
                447
              ],
              [
                530,
                479
              ],
              [
                495,
                493
              ],
              [
                482,
                461
              ]
            ]
          },
          {
            "char": "字",
            "char_confidence": 0.9999,
            "char_location": [
              [
                530,
                479
              ],
              [
                540,
                504
              ],
              [
                505,
                518
              ],
              [
                495,
                493
              ]
            ]
          }
        ],
        "confidence": 0.9999,
        "location": [
          [
            517,
            447
          ],
          [
            540,
            504
          ],
          [
            505,
            518
          ],
          [
            482,
            461
          ]
        ],
        "words": "文字"
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIS.0103",
  "error_msg": "The image size does not meet the requirements."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
