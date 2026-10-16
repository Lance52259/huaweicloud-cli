# RecognizeMyanmarDriverLicense

识别缅甸驾驶证中的文字信息，并返回识别的结构化结果。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/myanmar-driver-license`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。OCR支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。
    获取方法：进入“[企业项目管理](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-3#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用OCR服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用OCR服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用OCR服务，账单的企业项目会被分类到"default"中。
  --convert_unicode
    optional    boolean    body    - true：输出为unicode格式
    - false：输出为zawgyi格式
    如果参数值为空或无该参数，默认输出为zawgyi格式。
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过4096px，支持JPEG、JPG、PNG、BMP、TIFF格式。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过4096px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/intl/zh-cn/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeMyanmarDriverLicense --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeMyanmarDriverLicense --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "convert_unicode": true,
    "image": "value",
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeMyanmarDriverLicense --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.card_number
    string    缅文驾驶证号。
  result.card_number_en
    string    英文驾驶证号。
  result.name
    string    缅文名字。
  result.name_en
    string    英文名字。
  result.nrc_id
    string    缅文nrc号码。
  result.nrc_id_en
    string    英文nrc号码。
  result.birth
    string    缅文出生日期。
  result.birth_en
    string    英文出生日期。
  result.blood_group
    string    缅文血型。
  result.blood_group_en
    string    英文血型。
  result.expiried_date
    string    缅文有效期。
  result.expiried_date_en
    string    英文有效期。
  result.confidence.card_number
    number    缅文驾驶证号置信度。
  result.confidence.card_number_en
    number    英文驾驶证号置信度。
  result.confidence.name
    number    缅文名字置信度。
  result.confidence.name_en
    number    英文名字置信度。
  result.confidence.nrc_id
    number    缅文nrc号码置信度。
  result.confidence.nrc_id_en
    number    英文nrc号码置信度。
  result.confidence.birth
    number    缅文出生日期置信度。
  result.confidence.birth_en
    number    英文出生日期置信度。
  result.confidence.blood_group
    number    缅文血型置信度。
  result.confidence.blood_group_en
    number    英文血型置信度。
  result.confidence.expiried_date
    number    缅文有效期置信度。
  result.confidence.expiried_date_en
    number    英文有效期置信度。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "birth": "၅-၅-၁၉၉၂",
    "birth_en": "5-5-1992",
    "blood_group": "ဘီ",
    "blood_group_en": "2",
    "card_number": "XXXX",
    "card_number_en": "XXXX",
    "confidence": {
      "birth": 0.9998,
      "birth_en": 0.8973,
      "blood_group": 0.6772,
      "blood_group_en": 0.6721,
      "card_number": 0.8252,
      "card_number_en": 0.8971,
      "expiried_date": 0.9994,
      "expiried_date_en": 0.758,
      "name": 0.985,
      "name_en": 0.9528,
      "nrc_id": 0.9972,
      "nrc_id_en": 0.9993
    },
    "expiried_date": "၁၃-၁-၂၀၂၀",
    "expiried_date_en": "13-1-2020",
    "name": "XXXX",
    "name_en": "XXXX",
    "nrc_id": "XXX",
    "nrc_id_en": "XXX"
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
