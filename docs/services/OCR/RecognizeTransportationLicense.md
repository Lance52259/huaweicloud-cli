# RecognizeTransportationLicense

识别道路运输证首页中的文字信息，并返回识别的结构化结果。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section11)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。
说明： 如果图片中包含多张卡证票据，请调用[智能分类识别](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=OCR&api=AutoClassification)服务。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/transportation-license`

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
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过4096px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    
    图片文件Base64编码字符串，点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)查看详细获取方式。
  --return_adjusted_image
    optional    boolean    body    返回道路运输证（base64）的开关，默认false，取值范围包括：
    
    - true: 开启道路运输证（base64）的功能。
    - false: 关闭道路运输证（base64）的功能。
  --return_image_location
    optional    boolean    body    返回道路运输证在原图中的坐标位置的开关，默认false，取值范围包括：
    
    - true: 开启返回坐标位置的功能。
    - false: 关闭返回坐标位置的功能。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过4096px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeTransportationLicense --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeTransportationLicense --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "image": "value",
    "return_adjusted_image": true,
    "return_image_location": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeTransportationLicense --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.owner_name
    string    业户名称。
  result.license_number
    string    道路运输证号。
  result.vehicle_number
    string    车辆号牌。
  result.vehicle_type
    string    车辆类型。
  result.maximum_capacity
    string    吨(座)位。
  result.vehicle_size
    string    车辆尺寸。
  result.issuing_authority
    string    核发机关。
  result.issue_date
    string    发证日期。
  result.owner_address
    string    业户地址。
  result.economic_type
    string    经济类型。
  result.business_certificate
    string    经营许可证号。
  result.business_scope
    string    经营范围。
  result.expiry_date
    string    有效期。
  result.review_expiry_date
    string    审验有效期。
  result.assessed_technical_level
    string    技术等级评定。
  result.image_location.[N].[N]
    array<integer>    文字块的区域位置信息
  result.adjusted_image
    string    道路运输证图片的base64编码结果。仅在return_adjusted_image设置为true时返回该字段。
  result.is_temporary_certificate
    boolean    是否是待理证，取值范围包括：
    - true：是待理证
    - false：非待理证
  result.confidence
    object    相关字段的置信度信息，置信度越大，表示本次识别的对应字段的可靠性越高，在统计意义上，置信度越大，准确率越高。
    置信度由算法给出，不直接等价于对应字段的准确率。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "assessed_technical_level": "二级 20xx年08月",
    "confidence": {
      "assessed_technical_level": 0.8959,
      "expiry_date": 0.8526,
      "issue_date": 0.8969,
      "issuing_authority": 0.9983,
      "license_number": 0.9988,
      "maximum_capacity": 0.9793,
      "owner_name": 0.9963,
      "review_expiry_date": 0.9112,
      "vehicle_number": 0.9999,
      "vehicle_size": 0.9671,
      "vehicle_type": 0.918
    },
    "expiry_date": "2024年08月xx日",
    "issue_date": "2014-11-16",
    "issuing_authority": "临猗县道路运输管理所",
    "license_number": "晋交运管货字00000000号",
    "maximum_capacity": "0吨",
    "owner_name": "临猗县晋通货运有限公司",
    "review_expiry_date": "20xx年08月",
    "vehicle_number": "晋M000000（黄）",
    "vehicle_size": "6475*2000*3000毫米",
    "vehicle_type": "重型半挂牵引车-解放牌CA000000000000"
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
