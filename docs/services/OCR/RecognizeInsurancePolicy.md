# RecognizeInsurancePolicy

识别保险单图片上的文字信息，并将识别的结构化结果返回给用户。支持对多种版式保险单的扫描图片及手机照片进行结构化信息提取。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section23)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/insurance-policy`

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
  --detect_direction
    optional    boolean    body    为Boolean类型，若不传该字段，默认不检测图像倾斜角度文字方向，为True时，会检测倾斜角度并矫正识别
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    
    图片文件Base64编码字符串，点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)查看详细获取方式。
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

1. 执行 `hcloud OCR RecognizeInsurancePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeInsurancePolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "detect_direction": true,
    "image": "value",
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeInsurancePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.bank_name
    string    发卡行。
  result.bill_number.words
    string    对应识别出的文本内容
  result.bill_number.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.company.words
    string    对应识别出的文本内容
  result.company.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.effective_date.words
    string    对应识别出的文本内容
  result.effective_date.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.applicant_name.words
    string    对应识别出的文本内容
  result.applicant_name.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.applicant_sex.words
    string    对应识别出的文本内容
  result.applicant_sex.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.applicant_birthday.words
    string    对应识别出的文本内容
  result.applicant_birthday.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.applicant_id_type.words
    string    对应识别出的文本内容
  result.applicant_id_type.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.applicant_id_number.words
    string    对应识别出的文本内容
  result.applicant_id_number.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.insurant_list.[N].insurant_name.words
    string    对应识别出的文本内容
  result.insurant_list.[N].insurant_name.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.insurant_list.[N].insurant_sex.words
    string    对应识别出的文本内容
  result.insurant_list.[N].insurant_sex.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.insurant_list.[N].insurant_birthday.words
    string    对应识别出的文本内容
  result.insurant_list.[N].insurant_birthday.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.insurant_list.[N].insurant_id_type.words
    string    对应识别出的文本内容
  result.insurant_list.[N].insurant_id_type.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.insurant_list.[N].insurant_id_number.words
    string    对应识别出的文本内容
  result.insurant_list.[N].insurant_id_number.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.beneficiary_list.[N].beneficiary_name.words
    string    对应识别出的文本内容
  result.beneficiary_list.[N].beneficiary_name.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.beneficiary_list.[N].beneficiary_type.words
    string    对应识别出的文本内容
  result.beneficiary_list.[N].beneficiary_type.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.beneficiary_list.[N].beneficiary_order.words
    string    对应识别出的文本内容
  result.beneficiary_list.[N].beneficiary_order.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.beneficiary_list.[N].beneficiary_share.words
    string    对应识别出的文本内容
  result.beneficiary_list.[N].beneficiary_share.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.insurance_list.[N].insurance_name.words
    string    对应识别出的文本内容
  result.insurance_list.[N].insurance_name.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.insurance_list.[N].insurance_period.words
    string    对应识别出的文本内容
  result.insurance_list.[N].insurance_period.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.insurance_list.[N].insurance_amount.words
    string    对应识别出的文本内容
  result.insurance_list.[N].insurance_amount.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.insurance_list.[N].payment_frequency.words
    string    对应识别出的文本内容
  result.insurance_list.[N].payment_frequency.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.insurance_list.[N].payment_period.words
    string    对应识别出的文本内容
  result.insurance_list.[N].payment_period.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
  result.insurance_list.[N].payment_amount.words
    string    对应识别出的文本内容
  result.insurance_list.[N].payment_amount.location.[N].[N]
    array<integer>    对应识别出的四个顶点坐标
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "applicant_id_number": {
      "location": [
        [
          10,
          10
        ],
        [
          20,
          25
        ],
        [
          20,
          35
        ],
        [
          10,
          35
        ]
      ],
      "words": "214631270006529342"
    },
    "applicant_id_type": {
      "location": [
        [
          10,
          10
        ],
        [
          20,
          25
        ],
        [
          20,
          35
        ],
        [
          10,
          35
        ]
      ],
      "words": "身份证"
    },
    "applicant_name": {
      "location": [
        [
          10,
          10
        ],
        [
          20,
          25
        ],
        [
          20,
          35
        ],
        [
          10,
          35
        ]
      ],
      "words": "杨建国"
    },
    "beneficiary_list": [
      {
        "beneficiary_name": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "XXX"
        },
        "beneficiary_order": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "第一顺序"
        },
        "beneficiary_share": null,
        "beneficiary_type": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "生存保险金"
        }
      }
    ],
    "bill_number": {
      "location": [
        [
          10,
          10
        ],
        [
          20,
          25
        ],
        [
          20,
          35
        ],
        [
          10,
          35
        ]
      ],
      "words": "192365331963636"
    },
    "company": {
      "location": [
        [
          10,
          10
        ],
        [
          20,
          25
        ],
        [
          20,
          35
        ],
        [
          10,
          35
        ]
      ],
      "words": "华夏人寿保险股份有限公司"
    },
    "effective_date": {
      "location": [
        [
          10,
          10
        ],
        [
          20,
          25
        ],
        [
          20,
          35
        ],
        [
          10,
          35
        ]
      ],
      "words": "见特别约定"
    },
    "insurance_list": [
      {
        "insurance_amount": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "RMB50000.00"
        },
        "insurance_name": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "华夏黄金甲两全保险（分红型）"
        },
        "insurance_period": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "2025年7月17日零时"
        },
        "payment_frequency": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "月交"
        },
        "payment_period": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "2017年7月17日零时"
        }
      }
    ],
    "insurant_list": [
      {
        "insurant_id_number": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "XXXXXXXXXXXXXXXX"
        },
        "insurant_id_type": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "身份证"
        },
        "insurant_name": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "惠秀梅"
        },
        "insurant_sex": {
          "location": [
            [
              10,
              10
            ],
            [
              20,
              25
            ],
            [
              20,
              35
            ],
            [
              10,
              35
            ]
          ],
          "words": "女"
        }
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIS.0103",
  "error_msg": "The image size does not meet the requirements"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
