# RecognizeMvsInvoice

识别机动车销售发票、二手车销售发票图片（服务能自动分辨两种类型，返回对应的字段）中的文字内容，并将识别的结果以JSON格式返回给用户。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section17)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。
说明：
该增值税发票仅限于中华人民共和国境内使用的增值税发票。
如果图片中包含多张卡证票据，请调用[智能分类识别](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=OCR&api=AutoClassification)服务。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/mvs-invoice`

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
    
    图片的Base64编码，要求单个图片、PDF文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于100px，最长边不超过8000px。支持JPEG、JPG、PNG、BMP、TIFF、PDF格式。多页PDF仅识别第一页。
    
    图片文件Base64编码字符串，点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)查看详细获取方式。
  --return_confidence
    optional    boolean    body    如果为True，返回体中会包含confidence对象，内容是各字段的置信度。如果是False或者没有这个key，则返回体中不包含confidence对象。
  --return_text_location
    optional    boolean    body    如果为True，返回体中会包含text_location对象，内容是各字段的检测框四点坐标。如果是False或者没有这个key，则返回体中不包含text_location对象。
  --type
    optional    string    body    如果没有type字段则默认返回原机动车销售发票出参；
    若存在type字段但是不属于 auto、new或者used三个枚举值，API返回AIS.0101入参错误；
    如果type为auto，API自动判断发票类型，并在返回参数中添加type出参以指明发票类型；
    如果type为new，API在检测出的类型为机动车发票时返回原版机动车发票出参并添加type出参（“机动车销售统一发票”或“电子发票（机动车销售统一发票）”），不一致时报错AIS.0104图像质量差；
    如果type为used，API在检测出的类型为二手车时返回二手车发票出参，并添加type出参（“二手车销售统一发票”或“电子发票（二手车销售统一发票）”），不一致时报错AIS.0104图像质量差。
  --url
    optional    string    body    与image二选一。
    
    单个图片、PDF文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于100px，最长边不超过8000px。支持JPEG、JPG、PNG、BMP、TIFF、PDF格式。多页PDF仅识别第一页。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeMvsInvoice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeMvsInvoice --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "image": "value",
    "return_confidence": true,
    "return_text_location": true,
    "type": "value",
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeMvsInvoice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.code
    string    发票代码。
  result.number
    string    发票号码。
  result.machine_printed_code
    string    机打代码。
  result.machine_printed_number
    string    机打号码。
  result.issue_date
    string    开票日期。
  result.machine_number
    string    机器编号。
  result.buyer_name
    string    购买方名称、二手车买方单位/个人
  result.buyer_organization_number
    string    购买方身份证号码/组织机构代码。
  result.buyer_id
    string    购买方纳税人识别号、二手车买方单位代码/身份证号
  result.buyer_address
    string    二手车买方单位/个人住址。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.buyer_phone
    string    二手车买方单位/个人电话。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.seller_name
    string    销货单位名称、二手车卖方单位/个人
  result.seller_phone
    string    销售方电话、二手车卖方电话
  result.seller_id
    string    销售方纳税人识别号、二手车卖方单位代码/身份证号
  result.seller_account
    string    销售方账号。
  result.seller_address
    string    销售方地址、二手车卖方单位/个人地址
  result.licence_plate_number
    string    二手车车牌照号。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.registration_number
    string    二手车登记证号。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.dept_motor_vehicles
    string    二手车转入地车管所名称。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.seller_bank
    string    销售方开户行。
  result.vehicle_type
    string    车辆类型。
  result.brand_model
    string    厂牌型号。
  result.manufacturing_location
    string    产地。
  result.quality_certificate
    string    合格证号。
  result.import_certificate
    string    进口证明书号。
  result.inspection_number
    string    商检单号。
  result.engine_number
    string    发动机号码。
  result.vehicle_identification_number
    string    车辆识别代号/车架号码。
  result.tonnage
    string    吨位。
  result.seating_capacity
    string    限乘人数。
  result.tax_authority
    string    主管税务机关。
  result.tax_authority_code
    string    主管税务机关代码。
  result.tax_payment_receipt
    string    完税凭证号码。
  result.tax_rate
    string    增值税税率或征收率。
  result.tax
    string    增值税税额。
  result.tax_exclusive_price
    string    不含税价。
  result.total
    string    价税合计、二手车车价合计（小写）
  result.total_chinese
    string    价税合计大写、二手车车价合计（大写）
  result.fiscal_code
    string    税控码。
  result.auction_org_name
    string    二手车经营拍卖单位名称。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.auction_org_address
    string    二手车经营拍卖单位地址。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.auction_org_id
    string    二手车经营拍卖单位纳税人识别号。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.auction_org_bank_account
    string    二手车经营拍卖单位银行和账号。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.auction_org_phone
    string    二手车经营拍卖单位电话。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.used_vehicle_market_name
    string    二手车市场名称。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.used_vehicle_market_id
    string    二手车市场纳税人识别号。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.used_vehicle_market_address
    string    二手车市场地址。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.used_vehicle_market_bank_account
    string    二手车市场银行和账号。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.used_vehicle_market_phone
    string    二手车市场电话。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.reverse_issue
    boolean    二手车反向开具标识，True表示是反向开具发票，False表示不是反向开具发票。
    当请求参数"type"设置为"auto"或"used"时才返回。
  result.remark
    string    备注
  result.drawer_name
    string    开票人
  result.type
    string    枚举值，当入参中包含type时返回。取值范围包括：
    - 机动车销售统一发票
    - 电子发票（机动车销售统一发票）
    - 二手车销售统一发票
    - 电子发票（二手车销售统一发票）
  result.text_location
    object    检测框对象，内部为字段-框坐标对。如 code:[[x0, y0],[x1,y1],[x2,y2],[x3,y3]], 点的顺序是左上角、右上角、右下角、左下角。如果原图找不到字段，返回空列表。
    > 说明：
    - 输入数据格式是PDF时，返回的字段坐标仅用于参考，表示字段间的相对位置关系。若发票类型为电子发票（机动车销售统一发票）或电子发票（二手车销售统一发票），字段tax_authority和字段tax_authority_code的坐标位置统一为这两个字段的最大外接矩形。
  result.confidence
    object    字段文字内容置信度，内容为字段-字符置信度对,如code:0.9999。这个数值为字段中每个字符置信度，格式为fp32，保留四位。若字段不存在则返回0.0。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "brand_model": "东风日产牌/XXX",
    "buyer_id": "XXX",
    "buyer_name": "深圳市宝安区XXX",
    "buyer_organization_number": "XXX",
    "code": "144031624150",
    "engine_number": "XXX",
    "fiscal_code": "",
    "import_certificate": "",
    "inspection_number": "",
    "issue_date": "2017-07-19",
    "machine_number": "49991450XXXX",
    "machine_printed_code": "144031624150",
    "machine_printed_number": "00446874",
    "manufacturing_location": "大连市",
    "number": "00446874",
    "quality_certificate": "XXX",
    "seating_capacity": "5",
    "seller_account": "XXX",
    "seller_address": "深圳市宝安区松岗街道办XXX",
    "seller_bank": "建设银行深圳XX支行",
    "seller_id": "XXX",
    "seller_name": "深圳市XXX服务有限公司",
    "seller_phone": "0755-XXX",
    "tax": "￥21475.21",
    "tax_authority": "深圳市宝安区国家税务局XXX税务分局",
    "tax_authority_code": "144030614",
    "tax_exclusive_price": "￥126324.79",
    "tax_payment_receipt": "",
    "tax_rate": "17%",
    "tonnage": "",
    "total": "￥147800.00",
    "total_chinese": "壹拾肆万柒仟捌佰圆整",
    "vehicle_identification_number": "XXX",
    "vehicle_type": "多用途乘用车"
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
