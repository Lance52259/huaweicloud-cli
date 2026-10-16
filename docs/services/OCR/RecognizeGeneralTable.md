# RecognizeGeneralTable

用于识别用户上传的通用表格图片（或者用户提供的华为云上OBS的通用表格图片文件的URL）中的文字内容，并将识别的结果返回给用户。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section0)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/general-table`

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
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    
    图片文件Base64编码字符串，[点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)](tag:hc)[点击[这里](https://support.huaweicloud.com/intl/zh-cn/ocr_faq/ocr_01_0032.html)](tag:hk)查看详细获取方式。
  --return_char_location
    optional    boolean    body    返回单字符的坐标信息，可选值包括：
    - true：返回单字符的坐标
    - false：不返回
    
    未传入该参数时默认为false，即不返回。如果此参数为true时，return_text_loaction必须为true
  --return_confidence
    optional    boolean    body    是否返回置信度的开关，可选值包括：
    - true：返回置信度
    - false：不返回置信度
    
    > 说明：
    - 如果未传入该参数，系统默认为“false”，即不返回置信度。
  --return_excel
    optional    boolean    body    是否返回表格转换Microsoft Excel的base64编码字段。可选值包括：
    - true：返回'excel'字段，表示xlsx格式的表格识别结果的base64编码
    - false：不返回。默认为false
    
    > 说明：
    - 对返回的Excel编码，可用Python函数 base64.b64decode解码后保存为.xlsx文件。
  --return_rectification_matrix
    optional    boolean    body    可选值包括：
    - true：返回透视变换矩阵
    - false：不返回
    
    未传入该参数时默认为false，即不返回透视变换矩阵。
  --return_text_location
    optional    boolean    body    返回文本块坐标及单元格坐标信息，可选值如下所示：
    - true：返回文本块和单元格坐标
    - false：不返回
    
    > 说明：
    - 如果未传入该参数时默认为false，即不返回。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，[详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。](tag:hc)[详情参见[配置OBS访问权限](https://support.huaweicloud.com/intl/zh-cn/api-ocr/ocr_03_0132.html)。](tag:hk)
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
  --with_borders
    optional    boolean    body    可选值包括：
    - true：输入图像仅包含有线表格，仅进行有线表格识别。
    - false: 输入图像可能包含无线表格，同时进行有线表格与无线表格识别。
    
    未传入该参数时默认为false，即同时进行有线表格与无线表格识别。当确认输入仅包含有线表格时，该参数设为true可达到更优识别效果。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeGeneralTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeGeneralTable --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "image": "value",
    "return_char_location": true,
    "return_confidence": true,
    "return_excel": true,
    "return_rectification_matrix": true,
    "return_text_location": true,
    "url": "value",
    "with_borders": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeGeneralTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.words_region_count
    integer    文字区域数目。
  result.words_region_list.[N].type
    string    文字识别区域类型。
    - text：文本识别区域;
    - table：表格识别区域。
  result.words_region_list.[N].words_block_count
    integer    子区域识别文字块数目。
  result.words_region_list.[N].words_block_list.[N].words
    string    文字块识别结果。
  result.words_region_list.[N].words_block_list.[N].confidence
    number    字段的平均置信度，置信度越大，表示本次识别的对应字段的可靠性越高，在统计意义上，置信度越大，准确率越高。置信度由算法给出，不直接等价于对应字段的准确率。
  result.words_region_list.[N].words_block_list.[N].location.[N].[N]
    array<integer>    文字块位置信息。
  result.words_region_list.[N].words_block_list.[N].words_list.[N].words
    string    文字块识别结果。
  result.words_region_list.[N].words_block_list.[N].words_list.[N].confidence
    number    字段的平均置信度，置信度越大，表示本次识别的对应字段的可靠性越高，在统计意义上，置信度越大，准确率越高。置信度由算法给出，不直接等价于对应字段的准确率。
  result.words_region_list.[N].words_block_list.[N].words_list.[N].location.[N].[N]
    array<integer>    文字块位置信息。
  result.words_region_list.[N].words_block_list.[N].words_list.[N].char_list.[N].char
    string    单字符识别结果。
  result.words_region_list.[N].words_block_list.[N].words_list.[N].char_list.[N].char_confidence
    number    单字符的置信度，置信度越大，表示本次识别的文字的可靠性越高，在统计意义上，置信度越大，准确率越高。置信度由算法给出，不直接等价于对应字段的准确率。
  result.words_region_list.[N].words_block_list.[N].words_list.[N].char_list.[N].char_location.[N].[N]
    array<integer>    文字块位置信息。
  result.words_region_list.[N].words_block_list.[N].rows.[N]
    array<integer>    文字块占用的行信息。
  result.words_region_list.[N].words_block_list.[N].columns.[N]
    array<integer>    文字块占用的列信息。
  result.words_region_list.[N].words_block_list.[N].cell_location.[N].[N]
    array<integer>    单元格位置信息。
  result.excel
    string    表格图像转换为excel的base64编码，图像中的文字和表格按位置写入excel。对返回的excel编码可用base64.b64decode解码并保存为.xlsx文件。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "words_region_count": 2,
    "words_region_list": [
      {
        "type": "text",
        "words_block_count": 1,
        "words_block_list": [
          {
            "confidence": 0.9991,
            "words": "文字区域识别文字块1"
          }
        ]
      },
      {
        "type": "table",
        "words_block_count": 2,
        "words_block_list": [
          {
            "columns": [
              0
            ],
            "confidence": 0.9942,
            "rows": [
              0
            ],
            "words": "表格区域识别文字块1"
          },
          {
            "columns": [
              1,
              2
            ],
            "confidence": 0.914,
            "rows": [
              0
            ],
            "words": "表格区域识别文字块2"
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
