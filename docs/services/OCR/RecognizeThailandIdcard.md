# RecognizeThailandIdcard

识别泰国身份证中的文字信息，并返回识别的结构化结果。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/thailand-id-card`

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
  --return_idcard_type
    optional    boolean    body    是否返回身份证类型的开关，可选值如下所示：
    - true：返回身份证的类型，类型包括身份证原件、身份证复印件和屏幕翻拍
    - false：不返回身份证的类型
  --return_portrait_image
    optional    boolean    body    是否返回头像内容开关，可选值如下所示：
    - true：返回身份证头像照片的 base64 编码
    - false：不返回身份证头像照片的 base64 编码
    未传入该参数时默认为false，即不返回身份证头像照片的 base64 编码。
  --return_portrait_location
    optional    boolean    body    是否返回头像坐标的开关，可选值如下所示：
    - true：返回身份证头像的位置
    - false：不返回身份证头像的位置
  --return_text_location
    optional    boolean    body    识别到的文字块的区域位置信息。可选值包括：
    - true：返回各个文字块区域
    - false：不返回各个文字块区域
    
    如果无该参数，系统默认不返回文字块区域。如果输入参数不是Boolean类型，则会报非法参数错误。
  --side
    optional    string    body    - front：身份证正面
    - back：身份证背面
    如果参数值为空或无该参数，系统自动识别，建议填写，准确率更高。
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
```

## 请求示例

1. 执行 `hcloud OCR RecognizeThailandIdcard --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeThailandIdcard --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "image": "value",
    "return_idcard_type": true,
    "return_portrait_image": true,
    "return_portrait_location": true,
    "return_text_location": true,
    "side": "value",
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeThailandIdcard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.type
    string    返回证件类型，"normal"表示普通泰文证件，"pink"表示外国人身份证件
  result.name_en
    string    英文名。
  result.ref_number
    string    参考编码。
  result.side
    string    标示正面还是反面，取值为front或back。
  result.id_number
    string    身份证号。
  result.name_th
    string    泰文名字。
  result.first_name_en
    string    英文名字。
  result.last_name_en
    string    英文姓氏。
  result.date_of_birth_th
    string    泰文出生日期。
  result.date_of_birth_en
    string    英文出生日期。
  result.religion_th
    string    宗教。
  result.address_th
    string    地址。
  result.date_of_issue_th
    string    泰文签发日期。
  result.date_of_issue_en
    string    英文签发日期。
  result.date_of_expiry_th
    string    泰文有效期。
  result.date_of_expiry_en
    string    英文有效期。
  result.serial_number
    string    序列号。
  result.card_number
    string    身份证反面卡号。
  result.laser_number
    string    激光码。
  result.confidence.id_number
    number    身份证号置信度。
  result.confidence.name_th
    number    泰文名字置信度。
  result.confidence.name_en
    number    英文名置信度。
  result.confidence.ref_number
    number    参考编码置信度。
  result.confidence.first_name_en
    number    英文名字置信度。
  result.confidence.last_name_en
    number    英文姓氏置信度。
  result.confidence.date_of_birth_th
    number    泰文出生日期置信度。
  result.confidence.date_of_birth_en
    number    英文出生日期置信度。
  result.confidence.religion_th
    number    宗教置信度。
  result.confidence.address_th
    number    地址置信度。
  result.confidence.date_of_issue_th
    number    泰文签发日期置信度。
  result.confidence.date_of_issue_en
    number    英文签发日期置信度。
  result.confidence.date_of_expiry_th
    number    泰文有效期置信度。
  result.confidence.date_of_expiry_en
    number    英文有效期置信度。
  result.confidence.serial_number
    number    序列号置信度。
  result.confidence.card_number
    number    身份证反面卡号置信度。
  result.confidence.laser_number
    number    激光码置信度。
  result.portrait_image
    string    头像的base64编码。
    当输入参数“return_portrait_image”为“true”时，才返回该参数。
  result.portrait_location.[N].[N]
    array<integer>    头像在原图上的位置
  result.idcard_type
    string    身份证的类型。取值如下所示：
    - normal：身份证原件
    - copy：复印的身份证
    - screen：屏幕翻拍
    当输入参数“return_idcard_type”为“true”时，才返回该参数。
  result.text_location
    object    对应所有在原图上识别到的字段位置信息，包含所有文字区域四个顶点的二维坐标（x,y）。采用图像坐标系，坐标原点为图片左上角，x轴沿水平方向，y轴沿竖直方向。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "address_th": "XXXXX",
    "confidence": {
      "address_th": 0.624,
      "date_of_birth_en": 0.9997,
      "date_of_birth_th": 0.9996,
      "date_of_expiry_en": 0.61,
      "date_of_expiry_th": 0.9969,
      "date_of_issue_en": 1,
      "date_of_issue_th": 1,
      "first_name_en": 0.998,
      "id_number": 0.9999,
      "last_name_en": 0.9997,
      "name_th": 0.9994,
      "religion_th": 0.686,
      "serial_number": 0.9887
    },
    "date_of_birth_en": "5 Feb. 1950",
    "date_of_birth_th": "5 ก.พ. 2493",
    "date_of_expiry_en": "22 Feb. 2018",
    "date_of_expiry_th": "22 ก.พ. 2561",
    "date_of_issue_en": "4 Mar. 2011",
    "date_of_issue_th": "XX",
    "first_name_en": "XX",
    "id_number": "X XXXX XXXXX XX X",
    "idcard_type": "normal",
    "last_name_en": "XX",
    "name_th": "XXX",
    "portrait_image": "/9j/4AA... ",
    "portrait_location": [
      [
        576,
        237
      ],
      [
        741,
        237
      ],
      [
        739,
        430
      ],
      [
        574,
        431
      ]
    ],
    "religion_th": "XX",
    "serial_number": "XXXX-XX-XXXXX",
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
