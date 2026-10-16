# RecognizeSmartDocumentRecognizer

对证件、票据、表单等任意版式文档进行键值对提取、文字识别、以及表格识别等任务，实现进阶高效的自动化结构化返回。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section11)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/smart-document-recognizer`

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
  --character_mode
    optional    boolean    body    是否返回单字符信息。开启后，单字符识别结果将会在“ocr_result”中的“char_list”返回单字符信息。如果不传入该参数，则默认不返回单字符信息。
  --data
    optional    string    body    与url二选一。
    图片的Base64编码，要求单个图片、PDF文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    
    图像尺寸不小于15×15像素，最长边不超过30000像素，支持JPG/PNG/BMP/TIFF格式。
    PDF以144dpi的分辨率转为图像进行文档解析，需符合上述图像尺寸规定。若PDF有多页，当前仅对第1页进行识别。
  --erase_seal
    optional    boolean    body    是否打开印章擦除功能。可选值包括：
    - true：打开印章擦除功能。
    - false：关闭印章擦除功能。
    
    开启后，可提升印章遮挡区域的文字识别精度。
  --form
    optional    boolean    body    是否进行有线表单识别。有线表单指关键信息以有线单元格形式进行呈现，例如户口本、机动车发票等。若是，结果会以"form_result"这一关键字返回。
  --formula
    optional    boolean    body    是否进行公式识别，识别结果为latex序列。若是，结果会以“formula_result”这一关键字返回。
    
    - 开启公式识别后会降低响应速度。
    - 当前仅支持3行以内公式识别，不支持3行以上的多行公式。
  --image_layout
    optional    boolean    body    是否对文档中的图片进行二次版面分析。若是，结果会在“layout_result”中返回，并带有“image_layout”的关键字。
  --kv
    optional    boolean    body    是否进行键值对（key-value）提取。若是，结果会以“kv_result”这一关键字返回。
  --kv_map
    optional    string    body    需要传入字典的json序列化后字符串，用于对kv_result中的特定key值进行归一化映射。例如，kv_result中包含{"名称"："小明"}的键值对，若传入{"名称"："姓名"}的kv_map，则返回结果为{“姓名”：“小明”}。 
    > 参数传入示例：
    - "kv_map":"{\"名称\":\"姓名\"}"
  --language
    optional    string    body    语种选择，未传入该参数时默认为中英文识别模式。参考[华为云通用文字支持语种](https://support.huaweicloud.com/api-ocr/ocr_03_0042.html)。
  --layout
    optional    boolean    body    是否进行版面分析。若是，结果会以“layout_result”这一关键字返回。
  --pdf_page_number
    optional    integer    body    指定PDF页码识别。传入该参数时，则识别指定页码的内容。如果不传该参数，则默认识别第1页。
  --return_excel
    optional    boolean    body    仅当table为True时有效。是否返回表格转换Microsoft Excel的Base64编码字段。
  --single_orientation_mode
    optional    boolean    body    单朝向模式开关。可选值包括：
    - true：打开单朝向模式。
    - false：关闭单朝向模式。
    
    图片文字方向一致时，打开该开关可提升识别精度；图片文字方向不一致时，关闭该开关可支持多朝向文字识别。未传入该参数时默认为"true"，既默认图片中的文字方向为单朝向。
  --table
    optional    boolean    body    是否进行表格识别。此处表格特指逻辑表格，通常具有M行N列的形式，且第一行或第一列为表头。若是，结果会以“table_result”这一关键字返回。
  --url
    optional    string    body    与data二选一。
    
    单个图片、PDF文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图像尺寸不小于15×15像素，最长边不超过30000像素，支持JPG/PNG/BMP/TIFF格式。
    PDF以144dpi的分辨率转为图像进行文档解析，需符合上述图像尺寸规定。若PDF有多页，当前仅对第1页进行识别。
    图片或PDF的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeSmartDocumentRecognizer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeSmartDocumentRecognizer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "character_mode": true,
    "data": "value",
    "erase_seal": true,
    "form": true,
    "formula": true,
    "image_layout": true,
    "kv": true,
    "kv_map": "value",
    "language": "value",
    "layout": true,
    "pdf_page_number": 1,
    "return_excel": true,
    "single_orientation_mode": true,
    "table": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeSmartDocumentRecognizer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].ocr_result.direction
    number    图片朝向
  result.[N].ocr_result.words_block_count
    integer    识别文字块数目。
  result.[N].ocr_result.words_block_list.[N].words
    string    文字块识别结果。
  result.[N].ocr_result.words_block_list.[N].location.[N].[N]
    array<integer>    文字块的区域位置信息。
  result.[N].ocr_result.words_block_list.[N].confidence
    number    文字块识别结果的置信度。
  result.[N].ocr_result.words_block_list.[N].char_list.[N].char
    string    单字符识别结果。
  result.[N].ocr_result.words_block_list.[N].char_list.[N].char_confidence
    number    单字符的置信度，置信度越大，表示本次识别的文字的可靠性越高，在统计意义上，置信度越大，准确率越高。置信度由算法给出，不直接等价于对应字段的准确率。
  result.[N].ocr_result.words_block_list.[N].char_list.[N].char_location.[N].[N]
    array<integer>    文字块位置信息。
  result.[N].kv_result.kv_block_count
    integer    模型识别到的键值对数量。
  result.[N].kv_result.kv_block_list.[N].key
    string    key-value对（键值对）中的key，例如“姓名：小明”中的“姓名”
  result.[N].kv_result.kv_block_list.[N].value
    string    key-value对（键值对）中的value，例如“姓名：小明”中的“小明”
  result.[N].kv_result.kv_block_list.[N].words_block_count
    integer    该键值对中所包含的文本框数量。
  result.[N].kv_result.kv_block_list.[N].words_block_list.[N].words
    string    文字块识别结果。
  result.[N].kv_result.kv_block_list.[N].words_block_list.[N].location.[N].[N]
    array<integer>    文字块的区域位置信息。
  result.[N].kv_result.kv_block_list.[N].words_block_list.[N].type
    string    类型。
  result.[N].table_result.table_count
    integer    模型识别到的表格数量。
  result.[N].table_result.table_list.[N].location.[N].[N]
    array<integer>    文字块位置信息。
  result.[N].table_result.table_list.[N].words_block_count
    integer    表格中所包含的单元格数量。
  result.[N].table_result.table_list.[N].words_block_list.[N].words
    string    单元格内的文字识别结果。
  result.[N].table_result.table_list.[N].words_block_list.[N].rows.[N]
    array<integer>    文字块占用的行信息。
  result.[N].table_result.table_list.[N].words_block_list.[N].columns.[N]
    array<integer>    文字块占用的列信息。
  result.[N].table_result.table_list.[N].excel
    string    表格识别结果的base64编码，仅当return_excel为True时返回该字段。对返回的excel编码可用base64.b64decode解码并保存为.xlsx文件。
  result.[N].layout_result.layout_block_count
    integer    模型识别到的文档版面区域数量。
  result.[N].layout_result.layout_block_list.[N].location.[N].[N]
    array<integer>    文字块的区域位置信息。
  result.[N].layout_result.layout_block_list.[N].type
    string    文档区域类别，包含text、title、sub_title、image、image_caption、form、table、table_caption、header、footer、page_number、reference、formula、stamp、directory、footnote共16个类别。
  result.[N].layout_result.layout_block_list.[N].text
    string    文档区域文字内容。对于表格与图像，不返回其中的文字内容。
  result.[N].layout_result.layout_block_list.[N].words_ids.[N]
    array<integer>    文字识别结果索引列表，表示ocr_result的words_block_list中哪些文本框位于该文档区域内。
  result.[N].layout_result.layout_block_list.[N].table_id
    integer    仅当type为"table"且入参table为True时返回该字段，表示当前逻辑表格区域对应table_result中哪一项识别结果。
  result.[N].layout_result.layout_block_list.[N].form_id
    integer    仅当type为"form"且入参form为True时返回该字段，表示当前有线表单区域对应form_result中哪一项识别结果。
  result.[N].layout_result.layout_block_list.[N].formula_id
    integer    仅当type为"formula"且入参formula为True时返回该字段，表示当前公式识别区域对应formula_result中哪一项识别结果。
  result.[N].form_result.form_count
    integer    模型识别到的有线表单数量。
  result.[N].form_result.form_list.[N].location.[N].[N]
    array<integer>    文字块位置信息。
  result.[N].form_result.form_list.[N].words_block_count
    integer    表格中所包含的单元格数量。
  result.[N].form_result.form_list.[N].words_block_list.[N].words
    string    单元格内的文字识别结果。
  result.[N].form_result.form_list.[N].words_block_list.[N].rows.[N]
    array<integer>    文字块占用的行信息。
  result.[N].form_result.form_list.[N].words_block_list.[N].columns.[N]
    array<integer>    文字块占用的列信息。
  result.[N].form_result.form_list.[N].excel
    string    表格识别结果的base64编码，仅当return_excel为True时返回该字段。对返回的excel编码可用base64.b64decode解码并保存为.xlsx文件。
  result.[N].formula_result.formula_count
    integer    数学公式数量。
  result.[N].formula_result.formula_list.[N].formula
    string    数学公式识别结果，以latex字符串表示。
  result.[N].formula_result.formula_list.[N].location.[N].[N]
    array<integer>    数学公式位置信息
  result.[N].formula_result.formula_list.[N].type
    string    公式类别，取值包含formula、embedded_formula。
    formula: 独立公式
    embedded_formula: 行内公式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "formula_result": {
        "formula_count": 1,
        "formula_list": [
          {
            "formula": "\\\\int _ { L } \\\\left ( 2 x y ^ { 3 } - y ^ { 2 } \\\\cos x \\\\right ) \\\\mathrm { d } x + \\\\left ( 1 - 2 y \\\\sin x + 3 x ^ { 2 } y ^ { 2 } \\\\right ) \\\\mathrm { d } y",
            "location": [
              [
                171,
                919
              ],
              [
                950,
                919
              ],
              [
                950,
                967
              ],
              [
                171,
                967
              ]
            ]
          }
        ]
      }
    },
    {
      "layout_result": {
        "layout_block_count": 19,
        "layout_block_list": [
          {
            "location": [
              [
                1165,
                368
              ],
              [
                2031,
                368
              ],
              [
                2031,
                465
              ],
              [
                1165,
                465
              ]
            ],
            "text": "黑龙江增值税专用发票",
            "type": "title",
            "words_ids": [
              0
            ]
          },
          {
            "form_id": 0,
            "location": [
              [
                15,
                19
              ],
              [
                1078,
                19
              ],
              [
                1078,
                637
              ],
              [
                15,
                637
              ]
            ],
            "text": "xxxx",
            "type": "form",
            "words_ids": [
              2,
              3,
              4
            ]
          },
          {
            "location": [
              [
                18,
                180
              ],
              [
                1077,
                180
              ],
              [
                1077,
                636
              ],
              [
                18,
                636
              ]
            ],
            "table_id": 0,
            "text": "xxxx",
            "type": "table",
            "words_ids": [
              0,
              1,
              2
            ]
          }
        ]
      }
    },
    {
      "form_result": {
        "form_count": 1,
        "form_list": [
          {
            "excel": "UEsDBBQAAAAIAAAAIQBhXUk6TwEAAI8EAAATAAAAW0NvbnRlbnRfVHlwZX...",
            "location": [
              [
                15,
                19
              ],
              [
                1074,
                19
              ],
              [
                1074,
                636
              ],
              [
                15,
                636
              ]
            ],
            "words_block_count": 24,
            "words_block_list": [
              {
                "columns": [
                  0,
                  1,
                  2
                ],
                "rows": [
                  0
                ],
                "words": "xxx"
              },
              {
                "columns": [
                  0,
                  1,
                  2
                ],
                "rows": [
                  1
                ],
                "words": "xxxx"
              }
            ]
          }
        ]
      }
    },
    {
      "table_result": {
        "table_count": 1,
        "table_list": [
          {
            "excel": "xxxx",
            "location": [
              [
                275,
                967
              ],
              [
                2919,
                967
              ],
              [
                2919,
                1177
              ],
              [
                275,
                1177
              ]
            ],
            "words_block_count": 24,
            "words_block_list": [
              {
                "columns": [
                  0
                ],
                "rows": [
                  0
                ],
                "words": "货物或应税劳务、服务名称"
              },
              {
                "columns": [
                  1
                ],
                "rows": [
                  0
                ],
                "words": "规格型号"
              }
            ]
          }
        ]
      }
    },
    {
      "kv_result": {
        "kv_block_count": 25,
        "kv_block_list": [
          {
            "key": "开票日期",
            "value": "2017年08月31日",
            "words_block_count": 2,
            "words_block_list": [
              {
                "location": [
                  [
                    2241,
                    589
                  ],
                  [
                    2480,
                    592
                  ],
                  [
                    2480,
                    646
                  ],
                  [
                    2241,
                    643
                  ]
                ],
                "type": "key",
                "words": "开票日期"
              },
              {
                "location": [
                  [
                    2479,
                    591
                  ],
                  [
                    2850,
                    595
                  ],
                  [
                    2850,
                    649
                  ],
                  [
                    2479,
                    645
                  ]
                ],
                "type": "value",
                "words": "2017年08月31日"
              }
            ]
          }
        ]
      }
    },
    {
      "ocr_result": {
        "direction": 0.4767,
        "words_block_count": 67,
        "words_block_list": [
          {
            "confidence": 0.9552,
            "location": [
              [
                430,
                100
              ],
              [
                874,
                99
              ],
              [
                874,
                139
              ],
              [
                430,
                141
              ]
            ],
            "words": "黑龙江增值税专用发票"
          }
        ]
      }
    }
  ]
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
