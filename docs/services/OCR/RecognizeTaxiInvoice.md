# RecognizeTaxiInvoice

识别出租车发票中的文字信息，并返回识别的结构化结果。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section18)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。

说明：
如果图片中包含多张卡证票据，请调用[智能分类识别](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=OCR&api=AutoClassification)服务。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/taxi-invoice`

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
  --return_text_location
    optional    boolean    body    识别到的文字块的区域位置信息。可选值包括：
    
    - true：返回各个文字块区域
    
    - false：不返回各个文字块区域
    
    如果无该参数，系统默认不返回文字块区域。如果输入参数不是Boolean类型，则会报非法参数错误。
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

1. 执行 `hcloud OCR RecognizeTaxiInvoice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeTaxiInvoice --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "image": "value",
    "return_text_location": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeTaxiInvoice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.location
    string    归属地区。
  result.code
    string    发票代码。
  result.number
    string    发票号码。
  result.phone_number
    string    电话（包括电话、监督电话）。
  result.company
    string    单位。
  result.taxi_number
    string    车号。
  result.certificate_number
    string    证号。
  result.identification_number
    string    识别编号。
  result.date
    string    开票日期。
  result.boarding_time
    string    上车时间。
  result.alighting_time
    string    下车时间。
  result.time
    string    时间(起止时间、上下车时间)。
  result.unit_price
    string    单价。
  result.distance
    string    总里程。
  result.waiting_time
    string    等候时间。
  result.fare
    string    金额。
  result.fuel_oil_surcharge
    string    燃油附加费。
  result.call_service_surcharge
    string    电调费（预约费）。
  result.total
    string    实收金额。
  result.confidence
    object    相关字段的置信度信息，置信度越大，表示本次识别的对应字段的可靠性越高，在统计意义上，置信度越大，准确率越高。
    置信度由算法给出，不直接等价于对应字段的准确率。
  result.text_location
    object    对应所有在原图上识别到的字段位置信息，包含所有文字区域四个顶点的二维坐标（x,y）。采用图像坐标系，坐标原点为图片左上角，x轴沿水平方向，y轴沿竖直方向。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "alighting_time": "12:15",
    "boarding_time": "12:03",
    "call_service_surcharge": "0元",
    "certificate_number": "318809",
    "code": "131001862215",
    "company": "",
    "confidence": {
      "alighting_time": 0.9798,
      "boarding_time": 0.9847,
      "call_service_surcharge": 0.7843,
      "certificate_number": 0.9411,
      "code": 0.9998,
      "company": 0,
      "date": 0.9665,
      "distance": 0.9731,
      "fare": 0.9896,
      "fuel_oil_surcharge": 0.8433,
      "identification_number": 0,
      "location": 0.9977,
      "number": 0.9976,
      "phone_number": 0.859,
      "taxi_number": 0.9607,
      "time": 0.9798,
      "total": 0.9896,
      "unit_price": 0.9174,
      "waiting_time": 0.9936
    },
    "date": "2019-03-15",
    "distance": "7.8",
    "fare": "29.0元",
    "fuel_oil_surcharge": "0元",
    "identification_number": "",
    "location": "上海市",
    "number": "03965809",
    "phone_number": "6416292",
    "taxi_number": "G.U4082",
    "time": "12:03-12:15",
    "total": "29.0元",
    "unit_price": "2.50元",
    "waiting_time": "00:02.09"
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
