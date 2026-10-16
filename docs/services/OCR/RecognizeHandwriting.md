# RecognizeHandwriting

识别文档中的中英文手写文字、印刷文字信息，并将识别的结构化结果以JSON形式返回给用户。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section4)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/handwriting`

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
  --char_set
    optional    string    body    字符集设置，用户可以根据实际需要限定输出字符集范围。可选值如下所示。
    
    - "digit": 数字模式；
    
    - "letter": 大小写字母模式；
    
    - "digit_letter": 数字+字母模式；
    
    - "general": 数字+字母+中文模式；
    
    > 说明：
    - 未传入该参数时，默认为“general”模式。
  --detect_direction
    optional    boolean    body    校正图片的倾斜角度开关，可选值如下所示。
    - true：校正图片的倾斜角度；
    - false：不校正图片的倾斜角度。
    
    > 说明：
    - 支持任意角度的校正，未传入该参数时默认为“false”。
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于8px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    
    图片文件Base64编码字符串，点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)查看详细获取方式。
  --quick_mode
    optional    boolean    body    快速模式开关，针对单行文字图片（要求图片只包含一行文字，且文字区域占比超过50%），打开时可以更快返回识别内容。可选值包括：
    - true：打开快速模式；
    - false：关闭快速模式。
    
    > 说明：
    - 未传入该参数时默认为false，即关闭快速模式
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于8px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeHandwriting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeHandwriting --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "char_set": "value",
    "detect_direction": true,
    "image": "value",
    "quick_mode": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeHandwriting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.words_block_count
    integer    代表检测识别出来的文字块数目。
    "segment_digit" 和"segment"默认为1。
  result.words_block_list.[N].words
    string    文字块识别结果。
  result.words_block_list.[N].type
    string    说明该识别结果所属类型，例如：handwriting。
  result.words_block_list.[N].confidence
    number    文字块words的置信度。
  result.words_block_list.[N].location.[N].[N]
    array<integer>    文字块的区域位置信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "words_block_count": 2,
    "words_block_list": [
      {
        "confidence": 0.98,
        "location": [
          [
            282,
            45
          ],
          [
            461,
            47
          ],
          [
            460,
            77
          ],
          [
            280,
            76
          ]
        ],
        "type": "handwriting",
        "words": "大江东去"
      },
      {
        "confidence": 0.99,
        "location": [
          [
            949,
            52
          ],
          [
            1095,
            53
          ],
          [
            1100,
            87
          ],
          [
            953,
            86
          ]
        ],
        "type": "handwriting",
        "words": "浪淘尽"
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
