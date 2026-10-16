# RecognizeRealEstateCertificate

识别不动产证中的文字信息，并返回识别的结构化结果。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section11)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。
说明： 如果图片中包含多张卡证票据，请调用[智能分类识别](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=OCR&api=AutoClassification)服务。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/real-estate-certificate`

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
    optional    string    body    与url二选一。图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15像素，最长边不超过8192像素。支持JPG/PNG/BMP/TIFF格式。
    图片Base64编码示例如/9j/4AAQSkZJRgABAg...，带有多余前缀会产生The image format is not supported报错。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15像素，最长边不超过8192像素。支持JPG/PNG/BMP/TIFF格式。
    图片的url路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)>。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

```bash
hcloud OCR RecognizeRealEstateCertificate --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.issuer
    string    填发单位。
  result.issue_date
    string    填发日期。
  result.real_estate_certificate_no
    string    不动产证编号。
  result.mortgage_seals
    integer    抵押印章个数。
  result.canceled_mortgage_seals
    integer    注销的抵押印章个数。
  result.estate_location
    string    房屋坐落。
  result.total_floors
    string    总楼层数。
  result.floor
    string    所在层。
  result.year_built
    string    建成年份。
  result.structure
    string    结构。
  result.area
    string    建筑面积。
  result.revenue_stamps
    integer    印花税票个数。
  result.ownership_certificate_no
    string    产权证号。
  result.estate_holder
    string    房屋所有权人。
  result.obligee
    string    权利人。
  result.ownership
    string    共有情况。
  result.property_unit_no
    string    不动产单元号。
  result.right_type
    string    权利类型。
  result.right_nature
    string    权利性质。
  result.usage
    string    使用用途。
  result.intended_usage
    string    设计、规划用途。
  result.confidence
    object    各个字段的置信度。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "area": "白云区云峰大xx号中京国际贵阳北CBD建设项目B、C栋（B）x单元x层x号",
    "canceled_mortgage_seals": 0,
    "confidence": {
      "area": 0.6588,
      "canceled_mortgage_seals": 0,
      "estate_holder": 0,
      "estate_location": 0.8145,
      "floor": 0,
      "intended_usage": 0,
      "issue_date": 0.9198,
      "issuer": 0.974,
      "mortgage_seals": 0,
      "obligee": 0.8879,
      "ownership": 0.2806,
      "ownership_certificate_no": 0.8931,
      "property_unit_no": 0,
      "real_estate_certificate_no": 0.9475,
      "revenue_stamps": 0,
      "right_nature": 0,
      "right_type": 0,
      "structure": 0,
      "total_floors": 0,
      "usage": 0,
      "year_built": 0
    },
    "estate_holder": "xx",
    "estate_location": "上海浦东发展银行股份有限公司贵阳分行",
    "floor": "x",
    "intended_usage": "x",
    "issue_date": "2019-06-2x",
    "issuer": "北京市规划和国土资源管理委员会",
    "mortgage_seals": 0,
    "obligee": "抵押预告登记",
    "ownership": "林威",
    "ownership_certificate_no": "黔 （2019） 白云区 不动产权第 0009490 号",
    "property_unit_no": "x",
    "real_estate_certificate_no": "xx2010161776",
    "revenue_stamps": 0,
    "right_nature": "x",
    "right_type": "x",
    "structure": "x",
    "total_floors": "x",
    "usage": "x",
    "year_built": "x"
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
