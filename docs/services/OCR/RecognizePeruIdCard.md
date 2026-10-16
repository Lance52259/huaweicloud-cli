# RecognizePeruIdCard

识别秘鲁身份证图片中的文字内容，并将识别的结构化结果返回给用户。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/peru-id-card`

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
    图片最小边不小于15像素，最长边不超过8192像素，支持JPG/PNG/BMP/TIFF/PDF格式，支持识别多页PDF数据。
  --return_portrait_image
    optional    boolean    body    是否返回头像内容开关，可选值如下所示：
    
    - true: 返回身份证头像照片的 base64 编码。
    - false:  返回为空值。
    未传入该参数时默认为“false”，即返回为空值。
  --return_portrait_location
    optional    boolean    body    是否返回头像坐标的开关，可选值如下所示：
    
    - true: 返回身份证头像的位置坐标。
    - false: 返回为空值
    未传入该参数时默认为“false”，即返回为空。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15像素，最长边不超过8192像素，支持JPG/PNG/BMP/TIFF/PDF格式，支持识别多页PDF数据。
    图片的url路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/intl/zh-cn/api-ocr/ocr_03_0132.html)>。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizePeruIdCard --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizePeruIdCard --skeleton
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
hcloud OCR RecognizePeruIdCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.cui_number
    string    身份证号。
  result.first_surname
    string    第一姓氏。
  result.second_surname
    string    第二姓氏。
  result.given_name
    string    名。
  result.sex
    string    性别。
  result.marital_status
    string    婚姻状况。
  result.birth_date
    string    出生日期。
  result.nationality
    string    国籍。
  result.issue_date
    string    发行日期。
  result.expiry_date
    string    失效日期。
  result.birth_place
    string    出生地编码。
  result.voting_group
    string    投票组。
  result.organ_donation
    string    器官捐赠意愿。
  result.registration_date
    string    注册日期。
  result.portrait_image
    string    头像的base64编码。当输入参数“return_portrait_image”为“true”时，才返回该参数。
  result.portrait_location.[N].[N]
    array<integer>    头像位置信息。
  result.address
    string    地址。
  result.department
    string    大区。
  result.province
    string    省。
  result.district
    string    区。
  result.remarks
    string    备注。
  result.machine_code1
    string    机器码第一行。
  result.machine_code2
    string    机器码第二行。
  result.machine_code3
    string    机器码第三行。
  result.duplicate
    boolean    是否重新登记过。可选值如下所示：
    -  true: 已重新登记过
    -  false: 未重新登记过
  result.confidence.{*}
    number    相关字段的置信度信息，置信度越大，表示本次识别的对应字段的可靠性越高，在统计意义上，置信度越大，准确率越高。注：置信度由算法给出，不直接等价于对应字段的准确率。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "address": "xxx",
    "birth_date": "xx 01 1991",
    "birth_place": 240102,
    "confidence": {
      "address": 0.9021,
      "birth_date": 0.8828,
      "birth_place": 0.9122,
      "cui_number": 0.9282,
      "department": 0.8973,
      "district": 0.8647,
      "duplicate": 0.8703,
      "expiry_date": 0.9158,
      "first_surname": 0.9016,
      "given_name": 0.9307,
      "issue_date": 0.9226,
      "machine_code1": 0.8384,
      "machine_code2": 0.9363,
      "machine_code3": 0.9046,
      "marital_status": 0.6044,
      "nationality": 0.8826,
      "organ_donation": 0.8826,
      "portrait_image": 0.945,
      "portrait_location": 0.994,
      "province": 0.8769,
      "registration_date": 0.913,
      "remarks": 0.8476,
      "second_surname": 0.9309,
      "sex": 0.8633,
      "voting_group": 0.8826
    },
    "cui_number": "4687xxx3-4",
    "department": "xxx",
    "district": "xxx",
    "duplicate": false,
    "expiry_date": "13 11 2025",
    "first_surname": "LANDEO",
    "given_name": "YONATHAN DAVID",
    "issue_date": "31 12 xx21",
    "machine_code1": "I\u003cPER46873763\u003c0\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c",
    "machine_code2": "9101276M2511133PER\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c0",
    "machine_code3": "LANDEO\u003c\u003cYONATHAN\u003cDAVID\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c",
    "marital_status": "C",
    "nationality": "xx",
    "organ_donation": "xx",
    "portrait_image": "/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDA...",
    "portrait_location": [
      [
        25,
        55
      ],
      [
        138,
        55
      ],
      [
        139,
        216
      ],
      [
        26,
        217
      ]
    ],
    "province": "xxx",
    "registration_date": "26 03 2009",
    "remarks": "xxx",
    "second_surname": "CARHUALLANQUI",
    "sex": "M",
    "voting_group": "xx"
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
