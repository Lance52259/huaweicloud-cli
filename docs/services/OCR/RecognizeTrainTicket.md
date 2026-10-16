# RecognizeTrainTicket

识别火车票中的文字信息，并返回识别的结构化结果。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section22)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。
说明：
如果图片中包含多张卡证票据，请调用[智能分类识别](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=OCR&api=AutoClassification)服务。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/train-ticket`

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
    图片的Base64编码，要求单个图片、OFD文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF、OFD格式。OFD格式数据仅支持铁路电子客票。
    
    图片文件Base64编码字符串，点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)查看详细获取方式。
  --return_text_location
    optional    boolean    body    识别到的文字块的区域位置信息。可选值包括：
    
    - true：返回各个文字块区域
    
    - false：不返回各个文字块区域
    
    如果无该参数，系统默认不返回文字块区域。如果输入参数不是Boolean类型，则会报非法参数错误。
  --url
    optional    string    body    与image二选一。
    
    单个图片、OFD文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF、OFD格式。OFD格式数据仅支持铁路电子客票。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeTrainTicket --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeTrainTicket --skeleton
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
hcloud OCR RecognizeTrainTicket --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.ticket_id
    string    火车票左上角的车票ID。
  result.check_port
    string    检票口信息。
  result.train_number
    string    车次。
  result.departure_station
    string    始发站。
  result.destination_station
    string    终点站。
  result.departure_station_en
    string    始发站拼音。
  result.destination_station_en
    string    终点站拼音。
  result.departure_time
    string    开车时间。
  result.seat_number
    string    座位号。
  result.ticket_price
    string    票价，当为退票凭证时，表示退票费。
  result.sale_method
    string    售票方式。
  result.seat_category
    string    座位类别。
  result.ticket_changing
    string    标识信息，包含始发改签、退票、差额退票等。
  result.id_number
    string    车票持有人的身份证号。
  result.name
    string    车票持有人姓名。
  result.log_id
    string    车票最下方的序列号。
  result.sale_location
    string    车票售票地点。
  result.invoice_style
    string    类型。包含以下几种类型：
    - paper：纸质火车票
    - electronic：铁路电子客票
    - refund_old：退票费报销凭证
    - refund_new：纸质火车票退票凭证 
    - refund_electronic：铁路电子客票退票凭证
  result.issue_date
    string    开票时间
  result.discount_mark
    string    打折标识
  result.serial_number
    string    电子客票号
  result.tax_amount
    string    税金价格
  result.tax_rate
    string    税率
  result.air_conditioning
    string    是否是空调车厢
  result.original_invoice_number
    string    原发票号码
  result.unified_social_credit_code
    string    统一社会信用号码
  result.buyer_name
    string    购买方名称
  result.total_amount_excluding_tax
    string    不含税价格
  result.invoice_number
    string    发票号码
  result.seal_mark
    boolean    是否有印章，True表示有印章，False表示不含印章，字段默认为False
  result.title
    string    标题
  result.area
    string    地区
  result.receipt_number
    string    收据编码
  result.amount_in_figures
    string    小写票据金额
  result.amount_in_words
    string    大写票据金额
  result.confidence
    object    相关字段的置信度信息，置信度越大，表示本次识别的对应字段的可靠性越高，在统计意义上，置信度越大，准确率越高。
    置信度由算法给出，不直接等价于对应字段的准确率。
  result.text_location
    object    对应所有在原图上识别到的字段位置信息，包含所有文字区域四个顶点的二维坐标（x,y）。采用图像坐标系，坐标原点为图片左上角，x轴沿水平方向，y轴沿竖直方向。
    
    > 说明：输入数据格式是OFD时，返回的字段坐标为空列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "air_conditioning": "",
    "amount_in_figures": "",
    "amount_in_words": "",
    "area": "",
    "buyer_name": "",
    "check_port": "B6",
    "confidence": {
      "air_conditioning": 0,
      "amount_in_figures": 0,
      "amount_in_words": 0,
      "area": 0,
      "buyer_name": 0,
      "check_port": 0.9165,
      "destination_station": 0.9998,
      "destination_station_en": 0.9848,
      "discount_mark": 0,
      "id_number": 0.9986,
      "invoice_number": 0,
      "issue_date": 0,
      "log_id": 0.9968,
      "name": 0.996,
      "original_invoice_number": 0,
      "receipt_number": 0,
      "sale_method": 0.9836,
      "seal_mark": false,
      "seat_category": 0.9958,
      "seat_number": 0.9985,
      "serial_number": 0,
      "starting_station": 0.9982,
      "starting_station_en": 0.9254,
      "starting_time": 0.5141,
      "tax_amount": 0,
      "tax_rate": 0,
      "ticket_changing": 0.9,
      "ticket_id": 0.9992,
      "ticket_office": 0.9984,
      "ticket_rates": 0.9977,
      "title": 0,
      "total_amount_excluding_tax": 0,
      "train_number": 0.9968,
      "unified_social_credit_code": 0
    },
    "departure_station": "长沙南站",
    "departure_station_en": "Changshanan",
    "departure_time": "2017年12月12日20:39",
    "destination_station": "武汉站",
    "destination_station_en": "Wuhan",
    "discount_mark": "",
    "id_number": "1402271998****0012",
    "invoice_number": "",
    "invoice_style": "paper",
    "issue_date": "",
    "log_id": "65818301991213K090841",
    "name": "xxx",
    "original_invoice_number": "",
    "receipt_number": "",
    "sale_location": "长沙南售",
    "sale_method": "网",
    "seal_mark": false,
    "seat_category": "二等座",
    "seat_number": "03车03C号",
    "serial_number": "",
    "tax_amount": "",
    "tax_rate": "",
    "ticket_changing": "No",
    "ticket_id": "K090841",
    "ticket_price": "164.5元",
    "title": "",
    "total_amount_excluding_tax": "",
    "train_number": "G1138",
    "unified_social_credit_code": ""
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
