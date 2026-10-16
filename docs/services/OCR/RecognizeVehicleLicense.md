# RecognizeVehicleLicense

识别用户上传的行驶证图片（或者用户提供的华为云上OBS的行驶证图片文件的URL）中主页和副页的文字内容，并将识别的结果返回给用户。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section7)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。
说明：
如果图片中包含多张卡证票据，请调用[智能分类识别](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=OCR&api=AutoClassification)服务。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/vehicle-license`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。OCR支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。
    获取方法：进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用OCR服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用OCR服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用OCR服务，账单的企业项目会被分类到"default"中。
  --alarm
    optional    boolean    body    是否返回纸质行驶证图像的告警信息，可选值包括：
    - true：返回纸质行驶证图像的告警信息
    - false：不返回纸质行驶证图像的告警信息
    如果无该参数，系统默认不返回告警信息。如果输入参数不是Boolean类型，则会报非法参数错误。
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于100px，最长边不超过8192px。支持JPEG、JPG、PNG、BMP、TIFF格式。
    
    图片文件Base64编码字符串，点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)查看详细获取方式。
  --recognize_electronic_license
    optional    boolean    body    是否支持识别电子行驶证，取值范围：
    
    - true：支持识别电子行驶证
    
    - false：不支持识别电子行驶证
    
    默认不支持识别电子行驶证。如果输入参数不是Boolean类型，则会报非法参数错误。
  --return_issuing_authority
    optional    boolean    body    是否返回发证机关的开关，可选值包括：
    - true：返回发证机关
    - false：不返回发证机关
    
    > 说明：
    - 如果无该参数，系统默认不返回发证机关。如果输入参数不是Boolean类型，则会报非法参数错误。
  --return_text_location
    optional    boolean    body    识别到的文字块的区域位置信息。取值范围：
    
    - true：返回各个文字块区域
    
    - false：不返回各个文字块区域
    
    如果无该参数，系统默认不返回文字块区域。如果输入参数不是Boolean类型，则会报非法参数错误。
  --side
    optional    string    body    - front：行驶证主页
    
    - back：行驶证副页
    
    - double_side：行驶证双页信息
    
    > 说明： 如果参数值为空或无该参数，系统默认识别主页，建议填写，准确率更高。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于100px，最长边不超过8192px。支持JPEG、JPG、PNG、BMP、TIFF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeVehicleLicense --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeVehicleLicense --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm": true,
    "image": "value",
    "recognize_electronic_license": true,
    "return_issuing_authority": true,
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
hcloud OCR RecognizeVehicleLicense --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.type
    string    行驶证类型：
    
    - normal: 纸质行驶证
    
    - electronic: 电子行驶证
  result.number
    string    号牌号码。
  result.vehicle_type
    string    车辆类型。
  result.name
    string    所有人。
  result.address
    string    住址。
  result.use_character
    string    使用性质。
  result.model
    string    品牌型号。
  result.engine_no
    string    发动机号码。
  result.vin
    string    车辆识别代号。
  result.register_date
    string    注册日期。
  result.issue_date
    string    发证日期。
  result.issuing_authority
    string    发证机关。
  result.file_no
    string    档案编码。
  result.approved_passengers
    string    核定载人数。
  result.gross_mass
    string    总质量。
  result.unladen_mass
    string    整备质量。
  result.approved_load
    string    核定载质量。
  result.dimension
    string    外廓尺寸。
  result.traction_mass
    string    准牵引总质量。
  result.remarks
    string    备注。
  result.inspection_record
    string    检验记录。
  result.code_number
    string    条码号。
  result.text_location
    object    文本框在原图位置。输出左上、右上、右下、左下四个点坐标。
    
    当“return_text_location”设置为“true”时才返回。
  result.energy_type
    string    能源类型。
  result.color
    string    车身颜色。
  result.mandatory_scrapping_date
    string    强制报废日期。
  result.status.[N]
    array<string>    状态。
  result.front.number
    string    号牌号码。
  result.front.vehicle_type
    string    车辆类型。
  result.front.name
    string    所有人。
  result.front.address
    string    住址。
  result.front.use_character
    string    使用性质。
  result.front.model
    string    品牌型号。
  result.front.vin
    string    车辆识别代号。
  result.front.engine_no
    string    发动机号码。
  result.front.register_date
    string    注册日期。
  result.front.issue_date
    string    发证日期。
  result.front.issuing_authority
    string    发证机关。
  result.front.text_location
    object    文本框在原图位置。输出左上、右上、右下、左下四个点坐标。
    
    当“return_text_location”设置为“true”时才返回。
  result.front.alarm_result.detect_blocking_within_border_result
    boolean    -| 证件图像框内遮挡告警结果。 true：表示证件图片内部有被遮挡。 false：表示证件图片内部未被遮挡。
  result.front.alarm_result.detect_border_integrity_result
    boolean    -| 证件图像边框完整性告警结果。 true：表示边框不完整。 false：表示边框完整。
  result.front.alarm_confidence.blocking_within_border_score
    integer    证件图像框内遮挡告警分数，分数越高，证件图像框内遮挡的可能性越高。
  result.front.alarm_confidence.border_integrity_score
    integer    证件图像边框完整性告警分数，分数越高，证件图像边框不完整的可能性越高。
  result.back.number
    string    号牌号码。
  result.back.file_no
    string    档案编码。
  result.back.approved_passengers
    string    核定载人数。
  result.back.gross_mass
    string    总质量。
  result.back.unladen_mass
    string    整备质量。
  result.back.approved_load
    string    核定载质量。
  result.back.dimension
    string    外廓尺寸。
  result.back.traction_mass
    string    准牵引总质量。
  result.back.remarks
    string    备注。
  result.back.inspection_record
    string    检验记录。
  result.back.code_number
    string    条码号。
  result.back.energy_type
    string    能源类型。
  result.back.text_location
    object    文本框在原图位置。输出左上、右上、右下、左下四个点坐标。
    
    当“return_text_location”设置为“true”时才返回。
  result.back.alarm_result.detect_blocking_within_border_result
    boolean    -| 证件图像框内遮挡告警结果。 true：表示证件图片内部有被遮挡。 false：表示证件图片内部未被遮挡。
  result.back.alarm_result.detect_border_integrity_result
    boolean    -| 证件图像边框完整性告警结果。 true：表示边框不完整。 false：表示边框完整。
  result.back.alarm_confidence.blocking_within_border_score
    integer    证件图像框内遮挡告警分数，分数越高，证件图像框内遮挡的可能性越高。
  result.back.alarm_confidence.border_integrity_score
    integer    证件图像边框完整性告警分数，分数越高，证件图像边框不完整的可能性越高。
  result.alarm_result.detect_blocking_within_border_result
    boolean    -| 证件图像框内遮挡告警结果。 true：表示证件图片内部有被遮挡。 false：表示证件图片内部未被遮挡。
  result.alarm_result.detect_border_integrity_result
    boolean    -| 证件图像边框完整性告警结果。 true：表示边框不完整。 false：表示边框完整。
  result.alarm_confidence.blocking_within_border_score
    integer    证件图像框内遮挡告警分数，分数越高，证件图像框内遮挡的可能性越高。
  result.alarm_confidence.border_integrity_score
    integer    证件图像边框完整性告警分数，分数越高，证件图像边框不完整的可能性越高。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "address": "XX省XX市XX区XX街道XX号",
    "approved_load": "",
    "approved_passengers": "7人",
    "code_number": "*8800000666688*",
    "dimension": "4765×1795×1665mm",
    "engine_no": "27786XD",
    "file_no": "880008886666",
    "gross_mass": "2250kg",
    "inspection_record": "检验有效期至2013年11月京A(00)",
    "issue_date": "2013-05-08",
    "model": "东风日产牌DFLXXXXX",
    "name": "张三",
    "number": "京A8888",
    "register_date": "2013-05-08",
    "remarks": "",
    "traction_mass": "",
    "unladen_mass": "1237kg",
    "use_character": "非营运",
    "vehicle_type": "小型普通客车",
    "vin": "LXDB8CDH0998998"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "result": {
    "error_code": "AIS.0103",
    "error_msg": "The image size does not meet the requirements."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
