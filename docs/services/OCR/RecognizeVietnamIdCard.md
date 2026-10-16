# RecognizeVietnamIdCard

识别越南身份证中的文字信息，并将识别的结构化结果返回给用户。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/vietnam-id-card`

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
    图片最小边不小于15像素，最长边不超过8192像素。支持JPG/PNG/BMP/TIFF格式。
  --return_idcard_type
    optional    boolean    body    是否返回身份证拍摄类型的开关，可选值如下所示：
    - true：返回身份证的类型，类型包括身份证原件以及身份证复印件。
    - false：不返回身份证的类型。
  --return_portrait_image
    optional    boolean    body    是否返回头像内容开关，可选值如下所示：
    - true：返回身份证头像照片的 base64编码
    - false：：不返回身份证头像照片的 base64编码
    
    未传入该参数时默认为“false”，即不返回身份证头像照片的 base64 编码。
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
    optional    string    body    证件图片正反面信息。可选值包括：
    - front：越南身份证正面
    - back：越南身份证背面
    
    如果参数值为空或无该参数，系统自动识别，建议填写，准确率更高。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15像素，最长边不超过8192像素。支持JPG/PNG/BMP/TIFF格式。
    图片的url路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/intl/zh-cn/api-ocr/ocr_03_0132.html)>。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeVietnamIdCard --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeVietnamIdCard --skeleton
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
hcloud OCR RecognizeVietnamIdCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.side
    string    返回证件正反面。字段值为“front”或“back”
  result.number
    string    卡证编号。
  result.full_name
    string    姓名。
  result.birth_date
    string    出生日期。
  result.sex
    string    性别。
  result.nationality
    string    国籍。
  result.origin_place
    string    籍贯。
  result.residence_place
    string    居住地。
  result.expiry_date
    string    有效日期。
  result.personal_identification
    string    个人识别。当参数“side”为back时，返回此字段。
  result.issue_date
    string    签发日期。当参数“side”为back时，返回此字段。
  result.machine_code1
    string    身份证背面第一行机器码。当参数“side”为back时，返回此字段。
  result.machine_code2
    string    身份证背面第二行机器码。当参数“side”为back时，返回此字段。
  result.machine_code3
    string    身份证背面第三行机器码。当参数“side”为back时，返回此字段。
  result.confidence
    object    相关字段的置信度信息，置信度越大，表示本次识别的对应字段的可靠性越高，在统计意义上，置信度越大，准确率越高。注：置信度由算法给出，不直接等价于对应字段的准确率。
  result.portrait_image
    string    当参数return_portrait_image为true时，返回头像的base64编码。
  result.portrait_location.[N].[N]
    array<integer>    位置信息。
  result.idcard_type
    string    输入参数return_idcard_type为true时，返回身份证的类型：normal是身份证原件，copy是复印的身份证，screen是屏幕翻拍。
  result.text_location
    object    对应所有在原图上识别到的字段位置信息，包含所有文字区域四个顶点的二维坐标（x,y）。采用图像坐标系，坐标原点为图片左上角，x轴沿水平方向，y轴沿竖直方向。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "birth_date": "08-08-1980",
    "confidence": {
      "birth_date": 0.9998,
      "expiry_date": 0.9995,
      "full_name": 0.9983,
      "nationality": 0.9999,
      "number": 0.9993,
      "origin_place": 0.9855,
      "residence_place": 0.9984,
      "sex": 0.9999
    },
    "expiry_date": "08/07/2030",
    "full_name": "VŨ THỊ HẢI YẾN",
    "idcard_type": "normal",
    "nationality": "Việt Nam",
    "number": "784-1995-xxxxxxx-4",
    "origin_place": "Giới Phiên Thành phố Yên Bái Yên Bải",
    "portrait_image": "/9j/4AAQSkZJRgABAQAAAQABAA...",
    "portrait_location": [
      [
        217,
        359
      ],
      [
        582,
        360
      ],
      [
        573,
        882
      ],
      [
        199,
        885
      ]
    ],
    "residence_place": "Thôn Ngòi Châu Giới Phiên Thành phố Yên Bái Yên Bái",
    "sex": "Nữ",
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
