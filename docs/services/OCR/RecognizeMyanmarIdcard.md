# RecognizeMyanmarIdcard

识别缅文身份证中的文字信息，并返回识别的结构化结果。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/myanmar-id-card`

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
  --convert_unicode
    optional    boolean    body    - true：输出为unicode格式
    - false：输出为zawgyi格式
    如果参数值为空或无该参数，默认输出为zawgyi格式。
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
  --return_confidence
    optional    boolean    body    是否返回置信度的开关，可选值如下所示。
    - true：返回置信度
    - false：不返回置信度
    如果无该参数，系统默认不返回置信度。如果输入参数不是Boolean类型，则会报非法参数错误。
  --return_idcard_type
    optional    boolean    body    是否返回身份证类型的开关，可选值如下所示：
    - true：返回身份证的类型，类型包括身份证原件以及身份证复印件
    - false：不返回身份证的类型
    未传入该参数时默认为false，即不返回身份证头像照片的 base64 编码。
  --return_portrait_image
    optional    boolean    body    是否返回头像内容开关，可选值如下所示：
    - true：返回身份证头像照片的 base64 编码
    - false：不返回身份证头像照片的 base64 编码
  --return_portrait_location
    optional    boolean    body    是否返回头像坐标的开关，可选值如下所示：
    - true：返回身份证头像的位置
    - false：不返回身份证头像的位置
  --return_translation
    optional    boolean    body    是否返回转译信息的开关，可选值如下所示：
    - true: 返回转译信息。
    - false：不返回转译信息。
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

1. 执行 `hcloud OCR RecognizeMyanmarIdcard --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeMyanmarIdcard --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "convert_unicode": true,
    "image": "value",
    "return_confidence": true,
    "return_idcard_type": true,
    "return_portrait_image": true,
    "return_portrait_location": true,
    "return_translation": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeMyanmarIdcard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.side
    string    标示正面还是反面，取值为front或back。
  result.class
    string    身份证类型。取值如下所示：
    - new_version：新版身份证
    - old_version：旧版
  result.nrc_id
    string    身份证号码。
  result.issue_date
    string    签发日期。
  result.name
    string    姓名。
  result.father_name
    string    父亲名字。
  result.birth
    string    出生日期。
  result.bloodlines_religion
    string    族群或宗教。
  result.height
    string    身高。
  result.blood_group
    string    血型。
  result.card_id
    string    身份证的卡号（背面）。
  result.nrc_id_back
    string    背面的身份证号码。
  result.profession
    string    职业。
  result.address
    string    地址。
  result.confidence.nrc_id
    number    身份证号码置信度。
  result.confidence.issue_date
    number    签发日期置信度。
  result.confidence.name
    number    姓名置信度。
  result.confidence.birth
    number    出生日期置信度。
  result.confidence.bloodlines_religion
    number    族群或宗教置信度。
  result.confidence.height
    number    身高置信度。
  result.confidence.blood_group
    number    血型置信度。
  result.confidence.card_id
    number    身份证的卡号（背面）置信度。
  result.confidence.nrc_id_back
    number    背面的身份证号码。
  result.confidence.profession
    number    职业置信度。
  result.confidence.address
    number    地址置信度。
  result.portrait_image
    string    头像的base64编码。
    当输入参数“return_portrait_image”为“true”时，才返回该参数。
  result.portrait_location.[N].[N]
    array<integer>    头像在原图上的位置
  result.idcard_type
    string    身份证的类型。取值如下所示：
    - normal：身份证原件
    - copy：复印的身份证
    当输入参数“return_idcard_type”为“true”时，才返回该参数。
  result.translation_info.name_translation
    string    名字转译。仅当输入参数return_translation为true时，返回该字段。
  result.translation_info.father_name_translation
    string    父亲名字的转译。仅当输入参数return_translation为true时，返回该字段。
  result.translation_info.nrc_id_translation
    string    身份证号码转译。仅当输入参数return_translation为true时，返回该字段。
  result.translation_info.birth_translation
    string    出生日期转译。仅当输入参数return_translation为true时，返回该字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "birth": "၁၄.၁၀.၁၉၉၁",
    "blood_group": "ဘီ",
    "bloodlines_religion": "ဗမာ၊ဗုဒ္ဓ",
    "class": "new_version",
    "confidence": {
      "birth": 0.5216,
      "blood_group": 0.7541,
      "bloodlines_religion": 0.9774,
      "height": 0.7526,
      "issue_date": 0.5385,
      "name": 0.6641,
      "nrc_id": 0.7514
    },
    "father_name": "XXX",
    "height": "၅'၅\"",
    "idcard_type": "normal",
    "issue_date": "၂၀.၉.၂၀၁၁",
    "name": "XXXX",
    "nrc_id": "XXXXXXXX",
    "portrait_image": "/9j/4AA... ",
    "portrait_location": [
      [
        106,
        178
      ],
      [
        369,
        181
      ],
      [
        366,
        448
      ],
      [
        108,
        445
      ]
    ],
    "side": "front",
    "translation_info": {
      "birth_translation": "7.5.1992",
      "father_name_translation": "U Thein Po",
      "name_translation": "Ma Sandar Phy",
      "nrc_id_translation": "9/MaKhaNa(C)251959"
    }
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
