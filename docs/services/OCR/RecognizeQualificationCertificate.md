# RecognizeQualificationCertificate

识别道路运输从业资格证上的关键文字信息，并返回识别的结构化结果。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section25)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/transportation-qualification-certificate`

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

```bash
hcloud OCR RecognizeQualificationCertificate --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.id_number
    string    身份证号（非必有，依赖对应从业资格证板式）。
  result.assessment_date
    string    考核时间（非必有，依赖对应从业资格证板式）。
  result.certificate_number
    string    从业资格证号。
  result.file_number
    string    档案号（非必有，依赖对应从业资格证板式）。
  result.union_card_number
    string    福路通号（非必有，依赖对应从业资格证板式）。
  result.continuing_education_info
    string    继续教育信息（非必有，依赖对应从业资格证板式）。
  result.sex
    string    性别（非必有，依赖对应从业资格证板式）。
  result.phone_number
    string    联系电话（非必有，依赖对应从业资格证板式）。
  result.registration_date
    string    登记时间（非必有，依赖对应从业资格证板式）。
  result.work_unit
    string    单位（非必有，依赖对应从业资格证板式）。
  result.integrity_assessment_info
    string    诚信考核信息（非必有，依赖对应从业资格证板式）。
  result.nationality
    string    国籍（非必有，依赖对应从业资格证板式）。
  result.name
    string    姓名。
  result.address
    string    住址。
  result.driving_class
    string    准驾车型（非必有，依赖对应从业资格证板式）。
  result.issuing_authority
    string    发证机关（非必有，依赖对应从业资格证板式）。
  result.birth_date
    string    出生日期（非必有，依赖对应从业资格证板式）。
  result.qualification_category_list.[N].category
    string    诚信考核信息（非必有，依赖对应从业资格证板式）。
  result.qualification_category_list.[N].initial_issue_date
    string    初次领证日期（非必有，依赖对应从业资格证板式）
  result.qualification_category_list.[N].issue_date
    string    有效起始日期（非必有，依赖对应从业资格证板式）
  result.qualification_category_list.[N].expiry_date
    string    有效期至
  result.confidence.id_number
    number    身份证号置信度。
  result.confidence.assessment_date
    number    考核时间置信度。
  result.confidence.certificate_number
    number    从业资格证号置信度。
  result.confidence.file_number
    number    档案号置信度。
  result.confidence.union_card_number
    number    福路通号置信度。
  result.confidence.continuing_education_info
    number    继续教育信息置信度。
  result.confidence.sex
    number    性别置信度。
  result.confidence.phone_number
    number    联系电话置信度。
  result.confidence.registration_date
    number    登记时间置信度。
  result.confidence.work_unit
    number    单位置信度。
  result.confidence.integrity_assessment_info
    number    诚信考核信息置信度。
  result.confidence.nationality
    number    国籍置信度。
  result.confidence.name
    number    姓名置信度。
  result.confidence.address
    number    住址置信度。
  result.confidence.driving_class
    number    准驾车型置信度。
  result.confidence.issuing_authority
    number    发证机关置信度。
  result.confidence.birth_date
    number    出生日期置信度。
  result.confidence.qualification_category_list.[N].category
    number    诚信考核信息（非必有，依赖对应从业资格证板式）。
  result.confidence.qualification_category_list.[N].initial_issue_date
    number    初次领证日期（非必有，依赖对应从业资格证板式）
  result.confidence.qualification_category_list.[N].issue_date
    number    有效起始日期（非必有，依赖对应从业资格证板式）
  result.confidence.qualification_category_list.[N].expiry_date
    number    有效期至
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "address": "吉林省xxxx",
    "assessment_date": "11月11日",
    "birth_date": "1979/12/22",
    "certificate_number": "22038119xxxxxxxxxx",
    "confidence": {
      "address": 0.9565,
      "assessment_date": 0.9917,
      "birth_date": 0.9821,
      "certificate_number": 0.9957,
      "continuing_education_info": 0.9795,
      "driving_class": 0.5711,
      "file_number": 0.9873,
      "id_number": 0.9974,
      "integrity_assessment_info": 0.9983,
      "issuing_authority": 0.9234,
      "name": 0.9944,
      "nationality": 0.995,
      "phone_number": 0.8987,
      "qualification_category_list": [
        {
          "category": 0.9979,
          "expiry_date": 0.9988,
          "initial_issue_date": 0.9883,
          "issue_date": 0.9964
        }
      ],
      "registration_date": 0.9806,
      "sex": 0.9863,
      "union_card_number": 0.9973,
      "work_unit": 0.8285
    },
    "continuing_education_info": "2020年11月-2022年11月",
    "driving_class": "A2",
    "file_number": "3704020030xxxxxxxxxxxxxxxxx",
    "id_number": "140xxxxxxxxxxxxxxx",
    "integrity_assessment_info": "AAA 2019年11月-2020年11月",
    "issuing_authority": "长春市交通运输局",
    "name": "xxx",
    "nationality": "中国",
    "phone_number": "139xxxxxxxx",
    "qualification_category_list": [
      {
        "category": "经营性道路货物运输驾驶员",
        "expiry_date": "2027年06月22日",
        "initial_issue_date": "2006年04月03日",
        "issue_date": "2021年06月22日"
      }
    ],
    "registration_date": "2016年07月13日",
    "sex": "男",
    "union_card_number": "3105060xxxxxxxxxxxx",
    "work_unit": "无"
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
