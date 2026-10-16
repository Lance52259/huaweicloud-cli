# RecognizeIdDocument

识别身份证件图像，并将识别的结构化结果返回给用户。支持多个国家/地区的身份证、驾驶证和护照，具体国家/地区和证件列表详见表1国家/地区和证件列表。

**表1国家/地区和证件列表**

| 国家/地区  | 英文名称    | 国家/地区代码 country_region | 支持证件类型 id_type      |
| ---------- | ----------- | ---------------------------- | ------------------------- |
| 越南       | Vietnam     | VNM                          | PP、DL、ID                |
| 印度       | India       | IND                          | PP                        |
| 菲律宾     | Philippines | PHL                          | PP、DL、ID（仅支持UUMID） |
| 阿尔巴尼亚 | Albania     | ALB                          | PP、DL、ID                |
| 巴西       | BRAZIL      | BRA                          | PP                        |
| 印度尼西亚 | INDONESIA   | IDN                          | PP                        |
| 马来西亚   | MALAYSIA    | MYS                          | PP                        |
| 尼日利亚   | NIGERIA     | NGA                          | PP                        |
| 巴基斯坦   | PAKISTAN    | PAK                          | PP                        |
| 俄罗斯     | RUSSIA      | RUS                          | PP（仅支持国际标准版本）  |
| 中国台湾   | TAIWAN      | TWN                          | PP                        |
| 乌克兰     | UKRAINE     | UKR                          | PP                        |
| 泰国       | THAILAND    | THA                          | ID、PP                    |
| 智利       | CHILE       | CHL                          | ID、PP                    |
| 中国香港   | HONGKONG    | HKG                          | ID                        |

- PP: passport,国际护照
- DL: driving license,驾驶证
- ID: identification card,各国颁发的身份证类型证件，比如身份证、选民证、社保卡等。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/id-document`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。OCR支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。
    获取方法：进入“[企业项目管理](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-1#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用OCR服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用OCR服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用OCR服务，账单的企业项目会被分类到"default"中。
  --country_region.[N]
    optional    array<string>    body    证件签发国家或地区代码，命名遵循ISO-3166 3位代码。可选值。支持填写1个或多个国家/地区。指定参数后，服务只识别指定国家/地区的卡证，如留空，则识别所有地区卡证。建议国家/地区固定或有限范围的情况下填写。支持国家/地区列表见表1国家/地区和证件列表。
  --id_type.[N]
    optional    array<string>    body    证件类型。可选值。支持填写1种或多种证件。指定参数后，服务只识别指定类型的卡证，如留空，默认识别所有类型卡证，建议已知证件类型的情况下填写。支持证件类型如下：
    - PP: passport，国际护照。
    - DL: driving license，驾驶证。
    - ID: identification card，各国颁发的身份证类型证件，比如身份证、选民卡、社保卡等。
  --image
    optional    string    body    该参数与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于100px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF。
  --return_portrait_image
    optional    boolean    body    控制是否返回portrait_image（证件中的人像图片），True代表需要返回，False代表不需要。
  --url
    optional    string    body    该参数与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于100px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF。
    图片的url路径，目前支持：
    Image URL. Currently, the following URLs are supported:
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权。
    > 说明:
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeIdDocument --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeIdDocument --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "country_region": [
      {}
    ],
    "id_type": [
      {}
    ],
    "image": "value",
    "return_portrait_image": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeIdDocument --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.country_region
    string    证件签发国家或地区代码，命名遵循ISO-3166 3位代码。当前支持国家列表见表1。
  result.id_type
    string    证件类型，可选值如下：
    - PP: passport，国际护照。
    - DL: driving license，驾驶证。
    - ID: identification card，各国颁发的身份证类型证件，比如身份证、选民卡、社保卡等。
  result.side
    string    证件正面或反面,可选值：
    - front: 正面，一般是包含人像的那面
    - back: 背面
    对于只有一面的卡证，返回front
  result.first_name
    string    名
  result.last_name
    string    姓氏
  result.sex
    string    性别，可选值：
    M:男性
    F:女性
    X:中性
  result.nationality
    string    持有人国籍
  result.birth_date
    string    生日，格式为yyyy-mm-dd
  result.issue_date
    string    签发日期，yyyy-mm-dd
  result.expiry_date
    string    有效日期，yyyy-mm-dd
  result.document_number
    string    证件号码
  result.address
    string    持有人通讯地址
  result.issuing_authority
    string    签发机关
  result.portrait_image
    string    可选返回，证件头像图像base64编码
  result.confidence
    object    字段置信度，为0~1之间的小数，值越大，表明识别结果越可靠
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "country_region": "ALB",
    "id_type": "pp",
    "side": "front"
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
