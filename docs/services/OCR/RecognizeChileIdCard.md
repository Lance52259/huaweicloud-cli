# RecognizeChileIdCard

识别智利身份证图片中的文字内容，并返回识别的结构化结果。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/chile-id-card`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。OCR支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。
    获取方法：进入“[企业项目管理](https://console-intl.huaweicloud.com/eps/?region=la-south-2#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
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
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/intl/zh-cn/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

```bash
hcloud OCR RecognizeChileIdCard --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.surname.[N]
    array<string>    姓氏。
  result.given_name
    string    名。
  result.nationality
    string    国籍。
  result.sex
    string    性别。
  result.birth
    string    出生日。
  result.issue_date
    string    发行日。
  result.expiry_date
    string    有效期。
  result.document_number
    string    文档编号。
  result.number
    string    身份证号。
  result.confidence.surname
    number    姓氏置信度。
  result.confidence.given_name
    number    名置信度。
  result.confidence.nationality
    number    国籍置信度。
  result.confidence.sex
    number    性别置信度。
  result.confidence.birth
    number    出生日置信度。
  result.confidence.issue_date
    number    发行日置信度。
  result.confidence.expiry_date
    number    有效期置信度。
  result.confidence.document_number
    number    文档编号置信度。
  result.confidence.number
    number    身份证号置信度。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "birth": "21 FEB 1982",
    "confidence": {
      "birth": 0.9305,
      "document_number": 0.8181,
      "expiry_date": 0.7757,
      "given_name": 0.8106,
      "issue_date": 0.8518,
      "nationality": 0.7026,
      "number": 0.9528,
      "sex": 0.5879,
      "surname": 0.9584
    },
    "document_number": "100000001",
    "expiry_date": "10 AGO 2023",
    "given_name": "MARCELA CAROLINA",
    "issue_date": "1 SEP 2013",
    "nationality": "CHILENA",
    "number": "12.749.625-K",
    "sex": "F",
    "surname": [
      "FERNANDEZ",
      "GATICA"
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
