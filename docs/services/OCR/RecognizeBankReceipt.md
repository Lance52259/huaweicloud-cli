# RecognizeBankReceipt

支持对银行回单版式进行文字识别及键值对提取，实现高效的自动化结构化返回。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/bank-receipt`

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
    图像尺寸不小于15×15像素，最长边不超过8192像素，支持JPG/PNG/BMP/TIFF/PDF格式。 PDF以200dpi的分辨率转为图像进行识别，需符合上述图像尺寸规定。若PDF有多页，当前仅对第1页进行识别。
  --erase_seal
    optional    boolean    body    是否打开印章擦除功能。可选值包括：
    - true：打开印章擦除功能。
    - false：关闭印章擦除功能。
    
    开启后，可提升印章遮挡区域的文字识别精度。
  --page_num
    optional    integer    body    指定PDF页码识别。传入该参数时，则识别指定页码的内容。如果不传该参数，则默认识别第1页，该参数仅在文件为PDF格式时有效。
  --single_orientation_mode
    optional    boolean    body    单朝向模式开关。可选值包括：
    - true：打开单朝向模式。
    - false：关闭单朝向模式。
    
    图片文字方向一致时，打开该开关可提升识别精度；图片文字方向不一致时，关闭该开关可支持多朝向文字识别。未传入该参数时默认为"true"，既默认图片中的文字方向为单朝向。
  --url
    optional    string    body    与data二选一。
    
    单个图片、PDF文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图像尺寸不小于15×15像素，最长边不超过8192像素，支持JPG/PNG/BMP/TIFF/PDF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeBankReceipt --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeBankReceipt --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data": "value",
    "erase_seal": true,
    "page_num": 1,
    "single_orientation_mode": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeBankReceipt --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.bank_receipt_count
    integer    银行回单数量
  result.bank_receipt_list.[N].kv_pair_count
    integer    键值对数量
  result.bank_receipt_list.[N].bank_receipt_location.[N].[N]
    array<integer>    银行回单的区域位置信息。
  result.bank_receipt_list.[N].kv_pair_list.[N].key
    string    key-value对（键值对）中的key，例如"币别：人民币"中的"币别"。
  result.bank_receipt_list.[N].kv_pair_list.[N].value
    string    key-value对（键值对）中的value，例如"币别：人民币"中的“人民币”
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "bank_receipt_count": 2,
    "bank_receipt_list": [
      {
        "bank_receipt_location": [
          [
            44,
            34
          ],
          [
            1063,
            34
          ],
          [
            1063,
            393
          ],
          [
            44,
            393
          ]
        ],
        "kv_pair_count": 2,
        "kv_pair_list": [
          {
            "key": "币别",
            "value": "人民币元"
          },
          {
            "key": "日期",
            "value": 20230511
          }
        ]
      },
      {
        "bank_receipt_location": [
          [
            40,
            456
          ],
          [
            1063,
            456
          ],
          [
            1062,
            821
          ],
          [
            40,
            821
          ]
        ],
        "kv_pair_count": 5,
        "kv_pair_list": [
          {
            "key": "币别",
            "value": "人民币元"
          },
          {
            "key": "日期",
            "value": 20230512
          },
          {
            "key": "凭证号",
            "value": 604914889863
          },
          {
            "key": "用途",
            "value": "货款"
          },
          {
            "key": "钞汇标志",
            "value": "钞"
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
