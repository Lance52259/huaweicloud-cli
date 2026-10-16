# RecognizeMainlandTravelPermit

识别港澳居民来往内地通行证上的文字内容，并将识别的结构化结果返回给用户。支持港澳居民来往内地通行证和台湾居民来往内地通行证两种卡证。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/mainland-travel-permit`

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
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片尺寸不小于15×15像素，最长边不超过8192像素，支持JPG/PNG/BMP/TIFF格式。
  --return_portrait_image
    optional    boolean    body    是否返回头像内容开关，可选值如下所示：
    - true: 返回通行证头像照片的 base64 编码
    - false: 不返回通行证头像照片的 base64 编码
    未传入该参数时默认为“false”，即不返回身份证头像照片的 base64 编码。
  --return_portrait_location
    optional    boolean    body    是否返回头像坐标的开关，可选值如下所示：
    - true: 返回通行证头像的位置坐标
    - false: 不返回通行证头像的位置坐标
    未传入该参数时默认为“false”，即不返回身份证的头像坐标。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片尺寸不小于15×15像素，最长边不超过8192像素，支持JPG/PNG/BMP/TIFF格式。
    图片的url路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/intl/zh-cn/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeMainlandTravelPermit --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeMainlandTravelPermit --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "image": "value",
    "return_portrait_image": true,
    "return_portrait_location": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeMainlandTravelPermit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.name
    string    中文姓名。
  result.name_en
    string    英文姓名。
  result.birth_date
    string    出生日期。
  result.sex
    string    性别。
  result.valid_period
    string    有效期限。
  result.issuing_authority
    string    签发机关。
  result.number
    string    证件号。
  result.issue_place
    string    签发地点。
  result.issue_times
    string    签发次数。
  result.id_name
    string    回乡证背面的香港/澳门/台湾身份证姓名。
  result.id_number
    string    回乡证背面的香港/澳门/台湾身份证号码。
  result.machine_code1
    string    机读码第一行。
  result.machine_code2
    string    机读码第二行。
  result.machine_code3
    string    机读码第三行。
  result.type
    string    证件类别。可选值包括：
    - “港澳居民来往内地通行证”
    - “台湾居民来往大陆通行证”
  result.side
    string    证件图片正反面信息。可选值包括：
    - "front"：证件图片为正面
    - "back"：证件图片为反面
  result.portrait_image
    string    头像的base64编码。当输入参数“return_portrait_image”为“true”时，才返回该参数。
  result.portrait_location.[N].[N]
    array<integer>    头像在原图上的位置
  result.confidence.name
    number    中文姓名的置信度。
  result.confidence.name_en
    number    英文姓名的置信度。
  result.confidence.birth_date
    number    出生日期的置信度。
  result.confidence.sex
    number    性别的置信度。
  result.confidence.valid_period
    number    有效期限的置信度。
  result.confidence.issuing_authority
    number    签发机关的置信度。
  result.confidence.number
    number    证件号的置信度。
  result.confidence.issue_place
    number    签发地点的置信度。
  result.confidence.issue_times
    number    签发次数的置信度。
  result.confidence.type
    number    证件类别的置信度。
  result.confidence.side
    number    证件图片正反面信息的置信度。
  result.confidence.id_name
    number    回乡证背面的香港/澳门/台湾身份证姓名的置信度。
  result.confidence.id_number
    number    回乡证背面的香港/澳门/台湾身份证号码的置信度。
  result.confidence.machine_code1
    number    机读码第一行的置信度。
  result.confidence.machine_code2
    number    机读码第二行的置信度。
  result.confidence.machine_code3
    number    机读码第三行的置信度。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "birth_date": "1992.10.11",
    "confidence": {
      "birth_date": 0.9984,
      "issue_times": 0.9997,
      "issuing_authority": 0.9998,
      "name": 0.9999,
      "name_en": 0.9868,
      "number": 0.9999,
      "sex": 0.9999,
      "side": 1,
      "type": 0.9999,
      "valid_period": 0.9988
    },
    "issue_times": "00",
    "issuing_authority": "中华人民共和国出入境管理局",
    "name": "张三",
    "name_en": "ZHANG, SAN",
    "number": "E23xxxxxx",
    "sex": "男",
    "side": "front",
    "type": "港澳居民来往内地通行证",
    "valid_period": "1992.10.11-2002.04.04"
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
