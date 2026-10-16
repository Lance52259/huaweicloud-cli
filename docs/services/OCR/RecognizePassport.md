# RecognizePassport

识别用户上传的护照首页图片中的文字信息，并返回识别的结构化结果。当前版本支持中国护照的全字段识别。外国护照支持护照下方两行国际标准化的机读码识别，并可从中提取6-7个关键字段信息。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section8)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。
说明：
如果图片中包含多张卡证票据，请调用[智能分类识别](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=OCR&api=AutoClassification)服务。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/passport`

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
  --country_code
    optional    string    body    输入值为护照颁发国的国家码，根据国家码选择对应的护照识别服务。
    
    - 若输入中未选此字段，服务会根据自己识别判断的护照类型匹配相应的护照识别服务。
    
    - 若选择值为GENERAL，则选择护照机器码识别。
    
    - 若选择值为CHN，则选择中国护照全字段识别。
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    
    图片文件Base64编码字符串，[点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)](tag:hc)[点击[这里](https://support.huaweicloud.com/intl/zh-cn/ocr_faq/ocr_01_0032.html)](tag:hk)查看详细获取方式。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，[详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。](tag:hc)[详情参见[配置OBS访问权限](https://support.huaweicloud.com/intl/zh-cn/api-ocr/ocr_03_0132.html)。](tag:hk) 。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizePassport --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizePassport --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "country_code": "value",
    "image": "value",
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizePassport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.passport_type
    string    护照类型（P:普通因私护照、W:外交护照、G:公务护照）（英文）。
  result.country_code
    string    护照签发国的国家码（英文）。
  result.passport_number
    string    护照号码（英文）。
  result.nationality
    string    护照持有人国籍（英文）。
  result.surname
    string    姓（英文）。
  result.given_name
    string    名字（英文）。
  result.sex
    string    性别（英文）。
  result.date_of_birth
    string    出生日期（英文）。
  result.date_of_expiry
    string    护照有效期（英文）。
  result.date_of_issue
    string    护照签发日期（英文）。只有中国护照才返回此字段。
  result.place_of_birth
    string    出生地（英文）。
  result.place_of_issue
    string    签发地（英文）。
  result.issuing_authority
    string    签发机构（英文），其中对中国的英文简写统一输出为P.R.China。
  result.confidence
    object    相关字段的置信度信息，置信度越大，表示本次识别的对应字段的可靠性越高，在统计意义上，置信度越大，准确率越高。
    置信度由算法给出，不直接等价于对应字段的准确率。
  result.extra_info
    object    默认为空。对于部分常见国家的护照OCR服务，extra_info内会包含护照上由本地官方语言描述的字段信息及其他信息。
    如中国护照，里面会包含汉字表达的姓名、出生地等信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "confidence": {
      "country_code": 0.8949,
      "date_of_birth": 0.9998,
      "date_of_expiry": 0.9995,
      "date_of_issue": 0.9969,
      "given_name": 0.9729,
      "issuing_authority": 0.9985,
      "nationality": 0.9189,
      "passport_number": 0.9997,
      "passport_type": 0.9976,
      "place_of_birth": 0.836,
      "place_of_issue": 0.8859,
      "sex": 0.8175,
      "surname": 0.9729
    },
    "country_code": "CHN",
    "date_of_birth": "1990-12-12",
    "date_of_expiry": "2020-07-08",
    "date_of_issue": "2010-07-09",
    "extra_info": {
      "local_language": {
        "issuing_authority": "公安部出入境管理局",
        "name": "胡照",
        "nationality": "中国",
        "place_of_birth": "湖南",
        "place_of_issue": "广东",
        "sex": "女"
      }
    },
    "given_name": "ZHAO",
    "issuing_authority": "MPS Exit \u0026 Entry Administration",
    "nationality": "CHINESE",
    "passport_number": "ED9996060",
    "passport_type": "P",
    "place_of_birth": "HUNAN",
    "place_of_issue": "GUANGDONG",
    "sex": "F",
    "surname": "HU"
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
