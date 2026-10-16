# RecognizeCambodianIdCard

识别柬文身份证图片中的文字内容，并将识别的结构化结果返回给用户。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/cambodian-idcard`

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
  --detect_blocking_within_border
    optional    boolean    body    返回身份证内部是否有被遮挡的告警结果的开关，可选值如下所示
    - true：打开身份证内部是否有被遮挡的告警功能 
    - false：关闭身份证内部是否有被遮挡的告警功能
  --detect_blur
    optional    boolean    body    返回身份证模糊告警结果的开关，可选值如下所示
    - true:打开身份证是否模糊的告警功能
    - false：关闭身份证是否模糊的告警功能
  --detect_border_integrity
    optional    boolean    body    返回身份证边框完整性的告警结果的开关，可选值如下所示
    - true：打开身份证图像边框完整性告警功能 
    - false：关闭身份证图像边框完整性告警功能
  --detect_glare
    optional    boolean    body    返回身份证是否反光的告警结果的开关，可选值如下所示
    - true：打开身份证是否反光的告警功能 
    - false：关闭身份证是否反光的告警功能
  --detect_reproduce
    optional    boolean    body    返回判断身份证图像是否经过翻拍告警的开关，可选值如下所示
    - true:打开判断身份证图像是否经过翻拍告警的功能 
    - false:关闭判断身份证图像是否经过翻拍告警的功能
  --detect_tampering
    optional    boolean    body    返回身份证人像是否被篡改的告警结果的开关，可选值如下所示
    - true:  打开身份证人像是否被篡改的告警功能 
    - false：关闭身份证人像被篡改的告警功能
    不支持精细化的P图
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片尺寸不小于15像素，最长边不超过8192像素，支持JPG/PNG/BMP/TIF格式。
  --return_adjusted_image
    optional    boolean    body    返回身份证四点原图的base64编码
    - true: 返回身份证原图的base64编码 
    - false：不返回身份证原图的base64编码
  --return_idcard_type
    optional    boolean    body    是否返回身份证类型的开关，可选值如下所示：
    - true:返回身份证的类型，类型包括身份证原件以及身份证复印件
    - false：不返回身份证的类型
  --return_portrait_image
    optional    boolean    body    是否返回头像内容开关，可选值如下所示：
    - true: 返回身份证头像照片的 base64 编码
    - false: 不返回身份证头像照片的 base64 编码
    未传入该参数时默认为“false”，即不返回身份证头像照片的 base64 编码。
  --return_portrait_location
    optional    boolean    body    是否返回头像坐标的开关，可选值如下所示：
    - true: 返回身份证头像的位置坐标
    - false: 不返回身份证头像的位置坐标
    未传入该参数时默认为“false”，即不返回身份证的头像坐标。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片尺寸不小于15像素，最长边不超过8192像素，支持JPG/PNG/BMP/TIF格式。
    图片的url路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/intl/zh-cn/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeCambodianIdCard --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeCambodianIdCard --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "detect_blocking_within_border": true,
    "detect_blur": true,
    "detect_border_integrity": true,
    "detect_glare": true,
    "detect_reproduce": true,
    "detect_tampering": true,
    "image": "value",
    "return_adjusted_image": true,
    "return_idcard_type": true,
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
hcloud OCR RecognizeCambodianIdCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.id_number
    string    身份证号码。
  result.name_kh
    string    高棉语版姓名。
  result.name_en
    string    英文姓名。
  result.birth_date
    string    出生日期。
  result.sex
    string    性别。
  result.height
    string    身高。
  result.birth_place
    string    出生地。
  result.address
    string    地址，以空格分隔。
  result.issue_date
    string    签发起始日期。
  result.expiry_date
    string    签发结束日期。
  result.description
    string    图片中的个人特征。
  result.machine_code1
    string    机器码第一行。
  result.machine_code2
    string    机器码第二行。
  result.machine_code3
    string    机器码第三行。
  result.portrait_image
    string    头像的base64编码。
    当输入参数“return_portrait_image”为“true”时，才返回该参数。
  result.portrait_location.[N].[N]
    array<integer>    头像在原图上的位置
  result.idcard_type
    string    身份证的类型。当输入参数"idcard_type "为"true"时，才返回该参数。取值如下所示：
    - normal：身份证原件
    - copy：复印的身份证
  result.adjusted_image
    string    身份证原图的base64编码。
    当输入参数"return_adjusted_image"为"true"时，才返回该参数。
  result.detect_border_integrity_result
    boolean    身份证图片边框完整性告警结果，"true"表示边框不完整，"false"表示边框完整。仅在输入参数detect_border_integrity为true时，返回该字段。
  result.detect_blocking_within_border_result
    boolean    身份证图像框内是否存在遮挡的告警结果，"true"表示边框内部存在遮挡，"false"表示边框内部完整。仅在输入参数detect_blocking_within_border为true时，返回该字段。
  result.detect_blur_result
    boolean    身份证模糊告警结果，"true"表示图片模糊，"false"表示身份证清晰。仅在输入参数detect_blur为true时，返回该字段。
  result.detect_glare_result
    boolean    身份证反光告警结果，"true"表示身份证反光，"false"表示是身份证无反光。仅在输入参数detect_glare为true时，返回该字段。
  result.detect_tampering_result
    boolean    身份证人像被篡改的告警结果，"true"表示身份证人像被篡改，"false"表示是身份证人像未被篡改。仅在输入参数detect_tampering为true时，返回该字段。
  result.detect_reproduce_result
    boolean    身份证是否经过翻拍的告警结果，“true”表示身份证经过翻拍，“false”表示身份证未经过翻拍。仅在输入参数detect_reproduce为true时，返回该字段。
  result.score_info.idcard_type_score
    integer    告警分数，字段取值范围[0, 99]值大于50表示复印件，小于等于50表示原件，值越靠近99，表示复印件的可能性越大，值越靠近0，表示原件的可能性越大。
     仅在传入参数return_idcard_type为true时，返回该字段。
  result.score_info.border_integrity_score
    integer    告警分数，字段取值范围[0, 99]值大于50表示边框不完整，小于50表示边框完整，值越靠近99，表示边框不完整的可能性越大，值越靠近0，表示边框完整的可能性越大。
    仅在传入参数detect_border_integrity为true时，返回该字段。
  result.score_info.blocking_within_border_score
    integer    告警分数，字段取值范围[0, 99]值大于50表示框内有遮挡，小于50表示框内无遮挡，值越靠近99，表示框内有遮挡的可能性越大，值越靠近0，表示框内无遮挡的可能性越大。
    仅在传入参数detect_blocking_within_border为true时，返回该字段。
  result.score_info.blur_score
    integer    告警分数，字段取值范围[0, 99]值大于50表示身份证模糊，小于50表示身份证清晰，值越靠近99，表示身份证模糊的可能性越大，值越靠近0，表示身份证清晰的可能性越大。
    仅在传入参数detect_blur为true时，返回该字段。
  result.score_info.glare_score
    integer    告警分数，字段取值范围[0, 99]值大于50表示身份证反光，小于50表示身份证不反光，值越靠近99，表示身份证反光的可能性越大，值越靠近0，表示身份证不反光的可能性越大。
    仅在传入参数detect_glare为true时，返回该字段。
  result.score_info.tampering_score
    integer    告警分数，字段取值范围[0, 99]值大于50表示身份证人像被其他非身份证人像篡改过，小于50表示身份证人像未被篡改，值越靠近99，表示身份证人像被篡改的可能性越大，值越靠近0，表示身份证未人像被篡改的可能性越大。
    仅在传入参数detect_tampering为true时，返回该字段。
  result.score_info.reproduce_score
    integer    告警分数，字段取值范围[0, 99]值大于50表示身份证经过翻拍，小于50表示身份证未经过翻拍，值越靠近99，表示身份证图像被翻拍过的可能性越大，值越靠近0，表示身份证图像未被翻拍的可能性越大。
    仅在传入参数detect_reproduce为true时，返回该字段。
  result.confidence
    object    相关字段的置信度信息，置信度越大，表示本次识别的对应字段的可靠性越高，在统计意义上，置信度越大，准确率越高。
    置信度由算法给出，不直接等价于对应字段的准确率。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "address": "XXXXX",
    "adjusted_image": "/9j/4AAQSkZJRgABAQAAAQ...",
    "birth_date": "១០.០៧.១៩៩៩",
    "birth_place": "XXXXX",
    "confidence": {
      "address": 0.91185,
      "birth_date": 0.7749,
      "birth_place": 0.8282,
      "description": 0.9091,
      "expiry_date": 0.7983,
      "height": 0.8216,
      "id_number": 0.8345,
      "idcard_type": 0.998,
      "issue_date": 0.7509,
      "machine_code1": 0.9047,
      "machine_code2": 0.9292,
      "machine_code3": 0.898,
      "name_en": 0.7191,
      "name_kh": 0.8721,
      "sex": 0.8216
    },
    "description": "XXXXXX",
    "detect_blocking_within_border_result": false,
    "detect_blur_result": false,
    "detect_border_integrity_result": false,
    "detect_glare_result": false,
    "detect_reproduce_result": false,
    "detect_tampering_result": false,
    "expiry_date": "១៤.១២.២០២៥",
    "height": "១៥៨ ស.ម",
    "id_number": "XXXXX",
    "idcard_type": "normal",
    "issue_date": "១៥.១២.២០១៥",
    "machine_code1": "IDKHM040XXXXXXX\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c",
    "machine_code2": "990XXX2F25XXXXXXX\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c2",
    "machine_code3": "YOENG\u003c\u003cTHXXXXX\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c",
    "name_en": "YOENG THXXXXX",
    "name_kh": "យឹXXXXX",
    "portrait_image": "/9j/4AA….",
    "portrait_location": [
      [
        53,
        341
      ],
      [
        185,
        340
      ],
      [
        179,
        504
      ],
      [
        42,
        505
      ]
    ],
    "score_info": {
      "blocking_within_border_score": 2,
      "blur_score": 42,
      "border_integrity_score": 0,
      "glare_score": 0,
      "idcard_type_score": 0,
      "reproduce_score": 0,
      "tampering_score": 0
    },
    "sex": "ស្រី"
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
