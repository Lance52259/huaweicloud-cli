# RecognizeFinancialStatement

识别用户上传的表格图片中的文字内容，并将识别的结果返回给用户。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section24)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/financial-statement`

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
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    
    图片文件Base64编码字符串，点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)查看详细获取方式。
  --return_confidence
    optional    boolean    body    返回字段识别置信度，小数点后四位。可选值包括：
    - true：返回字段置信度;
    - false：不返回。
    
    > 说明：
    - 未传入该参数时默认为false，即不返回字段置信度。
  --return_excel
    optional    boolean    body    是否返回表格转换Microsoft Excel的base64编码字段。可选值包括：
    - true：返回’excel’字段，表示xlsx格式的表格识别结果的base64编码;
    - false：不返回。
    
    > 说明：
    - 对返回的Excel编码，可用Python函数 base64.b64decode解码后保存为xlsx文件。
  --return_image_size
    optional    boolean    body    返回矫正后的图像大小，可选值包括：
    - true：返回矫正图像大小;
    - false：不返回。
    
    > 说明：
    - 未传入该参数时默认为false，即不返回。
  --return_rectification_matrix
    optional    boolean    body    透视变换矩阵，可选值包括：
    - true：返回透视变换矩阵;
    - false：不返回。
    
    > 说明：
    - 未传入该参数时默认为false，即不返回透视变换矩阵。
  --return_table_location
    optional    boolean    body    返回表格坐标，可选值包括：
    - true：返回表格坐标;
    - false：不返回。
    
    > 说明：
    - 未传入该参数时默认为false，即不返回。
  --return_text_location
    optional    boolean    body    返回文本块坐标及单元格坐标信息，可选值包括：
    - true：返回文本块和单元格坐标;
    - false：不返回。
    
    > 说明：
    - 未传入该参数时默认为false，即不返回。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeFinancialStatement --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeFinancialStatement --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "image": "value",
    "return_confidence": true,
    "return_excel": true,
    "return_image_size": true,
    "return_rectification_matrix": true,
    "return_table_location": true,
    "return_text_location": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeFinancialStatement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.words_region_count
    integer    识别出来的表格、文本区域个数。
  result.words_region_list.[N].type
    string    区域属性：文本或表格。
  result.words_region_list.[N].words_block_count
    number    区域内文字块数目。对文本区，文字块以文本字段为单位；对表格区，文字块以单元格内所有字段为单位。
  result.words_region_list.[N].table_location.[N].[N]
    array<integer>    表格位置信息
  result.words_region_list.[N].words_block_list.[N].words
    string    文字块内容。当入参"return_text_location"为false时，每个单元格返回一个文本值，不同行文本由换行符 "\n" 拼接。
  result.words_region_list.[N].words_block_list.[N].location.[N].[N]
    array<integer>    文字块位置信息
  result.words_region_list.[N].words_block_list.[N].confidence
    number    文字块识别结果置信度信息，置信度越大，表示本次识别的对应字段的可靠性越大，在统计意义上，置信度越大正确率越高。注：置信度由算法给出，其不直接等价于对应字段的精度。
  result.words_region_list.[N].words_block_list.[N].rows.[N]
    array<integer>    单元格行信息，列表形式。多个连续值表示单元格垮多行。
  result.words_region_list.[N].words_block_list.[N].columns.[N]
    array<integer>    单元格列信息，列表形式。多个连续值表示单元格垮多列。
  result.words_region_list.[N].words_block_list.[N].cell_location.[N].[N]
    array<integer>    单元格位置信息
  result.excel
    string    表格图像转换为excel的base64编码，图像中的文字和表格按位置写入excel，可编辑。对返回的excel编码，可用base64.b64decode解码并保存为xlsx文件。
  result.image_size.height
    integer    矫正后图像的高。
  result.image_size.width
    integer    矫正后图像的宽。
  result.rectification_matrix.[N].[N]
    array<number>    返回透视变换矩阵
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "excel": "AQSkZJRgABAgEASABIAAD/4RFZRXhpZgAATU0AKg…",
    "image_size": {
      "height": 2501,
      "width": 1701
    },
    "words_region_count": 2,
    "words_region_list": [
      {
        "type": "text",
        "words_block_count": 1,
        "words_block_list": [
          {
            "confidence": 0.999,
            "words": "文字区域识别文字块1"
          }
        ]
      },
      {
        "table_location": [
          [
            120,
            106
          ],
          [
            200,
            106
          ],
          [
            200,
            351
          ],
          [
            120,
            351
          ]
        ],
        "type": "table",
        "words_block_count": 2,
        "words_block_list": [
          {
            "columns": [
              0
            ],
            "confidence": 0.9963,
            "rows": [
              0
            ],
            "words": "负债和所有者权益（或股东权益）"
          },
          {
            "columns": [
              1
            ],
            "confidence": 0.9999,
            "rows": [
              0
            ],
            "words": "行次"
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
  "error_code": "AIS.0103",
  "error_msg": "The image size does not meet the requirements."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
