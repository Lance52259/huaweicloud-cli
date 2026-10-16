# RecognizeVatInvoice

识别增值税发票的类别，以及图片中的文字内容，并以json格式返回识别的结构化结果，不支持真伪验证。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section15)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。
说明：
该增值税发票仅限于中华人民共和国境内使用的增值税发票。
支持的增值税发票包括：增值税专用发票、增值税普通发票、增值税电子普通发票、增值税电子专用发票、增值税电子普通发票（通行费）、增值税普通发票（卷票）。
如果图片中包含多张卡证票据，请调用智能分类识别服务。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/vat-invoice`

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
  --advanced_mode
    optional    boolean    body    默认为false，如果传参为true，则返回更多字段
  --image
    optional    string    body    该参数与url二选一。
    
    图片的Base64编码，要求单个图片、PDF、OFD文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于100px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF、PDF、OFD格式，多页PDF仅识别第一页。
    
    图片文件Base64编码字符串，点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)查看详细获取方式。
  --ofd_to_image_mode
    optional    boolean    body    OFD转图片的模式开关。针对输入文件为OFD时，有两种处理方案：
    方案一：直接解析OFD文件，并提取结构化信息
    方案二：转成图片后再进行识别，该方案更鲁棒，但是时延会显著增加
    取值范围包括：
    •  false：选择方案一
    •  true：选择方案二
    未传入该参数时默认为false，即选择方案一。
  --page_num
    optional    integer    body    页码，默认为1，返回第一页结果。如果传参不大于PDF页数，则返回对应PDF页的结果。
  --return_text_location
    optional    boolean    body    识别到的文字块的区域位置信息。可选值包括：
    
    - true：返回各个文字块区域
    
    - false：不返回各个文字块区域
    
    如果无该参数，系统默认不返回文字块区域。如果输入参数不是Boolean类型，则会报非法参数错误。
  --url
    optional    string    body    与image二选一。
    
    单个图片、PDF、OFD文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于100px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF、PDF、OFD格式，多页PDF仅识别第一页。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeVatInvoice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeVatInvoice --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "advanced_mode": true,
    "image": "value",
    "ofd_to_image_mode": true,
    "page_num": 1,
    "return_text_location": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeVatInvoice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.title
    string    增值税发票标题
  result.type
    string    增值税发票类型，取值包括：
    - special: 增值税专用发票
    
    - normal: 增值税普通发票
    
    - electronic: 增值税电子普通发票
    
    - special_electronic: 增值税电子专用发票
    
    - toll: 增值税电子普通发票（通行费）
    
    - roll: 增值税普通发票（卷票）
    
    - fully_digitalized_special_electronic: 全电专用发票
    
    - fully_digitalized_normal_electronic: 全电普通发票
  result.invoice_tag
    string    增值税发票左上角标志。取值包含：通行费、代开、成品油、收购、机动车、旅客运输服务。
    当"advanced_mode"设置为"true"时才返回。
  result.sum_amount
    string    小计金额，当传入为全电发票时返回此字段。
  result.sum_tax
    string    小计税额，当传入为全电发票时返回此字段。
  result.serial_number
    string    发票联次。 
    当"advanced_mode"设置为"true"时才返回。
  result.attribution
    string    发票归属地。 
    当"advanced_mode"设置为"true"时才返回。
  result.supervision_seal.[N]
    array<string>    发票监制章。
  result.code
    string    发票代码。
  result.print_code
    string    机打代码。
    当"advanced_mode"设置为"true"时才返回。
  result.machine_number
    string    机器编号。 
    当"advanced_mode"设置为"true"时才返回。
  result.print_number
    string    机打号码。 
    当"advanced_mode"设置为"true"时才返回。
  result.check_code
    string    发票校验码，特定类型增值税发票内不存在该信息时返回空字符串。
  result.number
    string    发票号码。
  result.issue_date
    string    开票日期。
  result.encryption_block
    string    密码区。
  result.buyer_name
    string    购买方名称。
  result.buyer_id
    string    购买方纳税人识别号。
  result.buyer_address
    string    购买方地址、电话。
  result.buyer_bank
    string    购买方开户行及帐号。
  result.seller_name
    string    销售方名称。
  result.seller_id
    string    销售方纳税人识别号。
  result.seller_address
    string    销售方地址、电话。
  result.seller_bank
    string    销售方开户行及帐号。
  result.subtotal_amount
    string    合计金额。
  result.subtotal_tax
    string    合计税额。
  result.total
    string    价税合计。
  result.total_in_words
    string    价税合计（大写）。 
    当"advanced_mode"设置为"true"时才返回。
  result.remarks
    string    备注。 
    当"advanced_mode"设置为"true"时才返回。
  result.receiver
    string    收款人。 
    当"advanced_mode"设置为"true"时才返回。
  result.reviewer
    string    复核。 
    当"advanced_mode"设置为"true"时才返回。
  result.issuer
    string    开票人。 
    当"advanced_mode"设置为"true"时才返回。
  result.seller_seal.[N]
    array<string>    销售方发票专用章。
  result.item_list.[N].name
    string    货物或应税劳务、服务名称。
  result.item_list.[N].specification
    string    规格型号。
  result.item_list.[N].unit
    string    单位。
  result.item_list.[N].quantity
    string    数量。
  result.item_list.[N].unit_price
    string    单价。
  result.item_list.[N].license_plate_number
    string    车牌号码。
    当“advanced_mode”设置为“true”，且当“type”被识别为“toll”或“invoice_tag”被识别为“通行费”时才返回。
  result.item_list.[N].amount
    string    金额。
  result.item_list.[N].tax_rate
    string    税率。
  result.item_list.[N].tax
    string    税额。
  result.item_list.[N].end_date
    string    通行日期止。
    当“advanced_mode”设置为“true”，且当“type”被识别为“toll”或“invoice_tag”被识别为“通行费”时才返回。
  result.item_list.[N].start_date
    string    通行日期起。
    当“advanced_mode”设置为“true”，且当“type”被识别为“toll”或“invoice_tag”被识别为“通行费”时才返回。
  result.item_list.[N].vehicle_type
    string    车辆类型。
    当“advanced_mode”设置为“true”，且当“type”被识别为“toll”或“invoice_tag”被识别为“通行费”时才返回。
  result.province
    string    省。
  result.city
    string    市。
  result.total_pages
    string    总页码。
  result.current_page
    string    当前页码。
  result.confidence
    object    各个字段的置信度。 当“advanced_mode”设置为“true”时才返回。
  result.text_location
    object    文本框在原图位置。输出左上、右上、右下、左下四个点坐标。当"return_text_location"设置为“true”时才返回。
  result.belong_buyer_name
    string    销货清单的购买方名称。
    当传入图片为发票销货清单时返回此字段。
  result.belong_seller_name
    string    销货清单的销售方名称。
    当传入图片为发票销货清单时返回此字段。
  result.belong_vat_code
    string    所属的增值税发票代码。
    当传入图片为发票销货清单时返回此字段。
  result.belong_number
    string    销货清单的开票号码。
    当传入图片为发票销货清单时返回此字段。
  result.belong_pages
    string    销货清单的总页码数。
    当传入图片为发票销货清单时返回此字段。
  result.belong_current_page
    string    销货清单的当前页码。
    当传入图片为发票销货清单时返回此字段。
  result.belong_remarks
    string    销货清单的备注。
    当传入图片为发票销货清单时返回此字段。
  result.belong_issue_date
    string    销货清单的填开日期。
    当传入图片为发票销货清单时返回此字段。
  result.sales_mark
    boolean    是否是销货清单，可选值为：
    - true：输入图片是销货清单。
    - false：输入图片不是销货清单。
  result.belong_sum_amount
    string    销货清单的小计金额。
    当传入图片为发票销货清单时返回此字段。
  result.belong_sum_tax
    string    销货清单的小计税额。
    当传入图片为发票销货清单时返回此字段。
  result.belong_subtotal_amount
    string    销货清单的总计或者合计金额。
    当传入图片为发票销货清单时返回此字段。
  result.belong_subtotal_tax
    string    销货清单的总计税额。
    当传入图片为发票销货清单时返回此字段。
  result.belong_discount_amount
    string    销货清单的折扣金额。
    当传入图片为发票销货清单时返回此字段。
  result.belong_discount_tax
    string    销货清单的折扣税额。
    当传入图片为发票销货清单时返回此字段。
  result.belong_item_list.[N].name
    string    货物或应税劳务、服务名称。
  result.belong_item_list.[N].item_number
    string    序号。
  result.belong_item_list.[N].specification
    string    规格型号。
  result.belong_item_list.[N].unit
    string    单位。
  result.belong_item_list.[N].quantity
    string    数量。
  result.belong_item_list.[N].unit_price
    string    单价。
  result.belong_item_list.[N].amount
    string    金额。
  result.belong_item_list.[N].tax_rate
    string    税率。
  result.belong_item_list.[N].tax
    string    税额。
  result.passenger_travel_item_list.[N].traveler_name
    string    出行人。
  result.passenger_travel_item_list.[N].id_number
    string    有效身份证件号。
  result.passenger_travel_item_list.[N].travel_date
    string    出行日期。
  result.passenger_travel_item_list.[N].departure_location
    string    出发地。
  result.passenger_travel_item_list.[N].arrival_location
    string    到达地。
  result.passenger_travel_item_list.[N].class
    string    等级。
  result.passenger_travel_item_list.[N].transportation_type
    string    交通工具类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "attribution": "深圳",
    "buyer_address": "XXXX",
    "buyer_bank": "XX银行20384543252XXXX",
    "buyer_id": "917107277650880665",
    "buyer_name": "XX有限公司",
    "check_code": "",
    "city": "深圳市",
    "code": "310316XXXX",
    "confidence": {
      "attribution": 0.996,
      "buyer_address": 0,
      "buyer_bank": "0. 0000",
      "buyer_id": 0.9869,
      "buyer_name": 0.9854,
      "check_code": 0.843,
      "city": 0.9936,
      "code": 0.99999,
      "encryption_block": 0.9922,
      "issue_date": 0.9848,
      "issuer": 0.9872,
      "item_list": [
        {
          "amount": 0.8227,
          "end_date": 0,
          "license_plate_number": 0,
          "name": 0.9779,
          "quantity": 0,
          "specification": 0,
          "start_date": 0,
          "tax": 0.8394,
          "tax_rate": 0.5183,
          "unit": 0,
          "unit_price": 0,
          "vehicle_type": 0
        }
      ],
      "machine_number": 0.907,
      "number": 1.9856,
      "print_number": 0,
      "province": 0.9936,
      "receiver": 0.985,
      "remarks": 0.8762,
      "reviewer": 0.9759,
      "seller_address": 0.9952,
      "seller_bank": 0.9829,
      "seller_id": 0.9914,
      "seller_name": 0.9883,
      "seller_seal": [
        0.9883,
        0.9914,
        0.9999
      ],
      "serial_number": 0.9652,
      "subtotal_amount": 0.9533,
      "subtotal_tax": 0.9167,
      "supervision_seal": [
        0.997,
        0.9945,
        0.996
      ],
      "title": 0.9962,
      "total": 0.9444,
      "total_in_words": 0.9854,
      "type": 0.996
    },
    "encryption_block": "6/+1+733\u003c672085+063\u003e82\u003e30\u003c1872/1\u003c\u003e*312671\u003c9\u003c1-11208-746599*6/\u003e+7\u003e2163+141-8737*4932+7970*11892126\u003e0*-+7+78\u003e1",
    "issue_date": "2017年08月30日",
    "issuer": "XX",
    "item_list": [
      {
        "amount": "8400.00",
        "end_date": "",
        "license_plate_number": "",
        "name": "食品A",
        "quantity": "300",
        "specification": "200g/盒",
        "start_date": "",
        "tax": "1428.00",
        "tax_rate": "17%",
        "unit": "盒",
        "unit_price": "28.00",
        "vehicle_type": ""
      }
    ],
    "machine_number": "310316XXXX",
    "number": "60543XXX",
    "print_number": "",
    "province": "广东省",
    "receiver": "XX",
    "remarks": "校验码11XXXXXXXXXXX",
    "reviewer": "XX",
    "seller_address": "XXXX",
    "seller_bank": "XX银行991101526087XXXX",
    "seller_id": "9351099411892126",
    "seller_name": "餐饮有限公司",
    "seller_seal": [
      "深圳市XXX有限公司",
      "91440300736259277E",
      "发票专用章"
    ],
    "serial_number": "第二联：发票联",
    "subtotal_amount": "￥8850.00",
    "subtotal_tax": "￥1504.50",
    "supervision_seal": [
      "全国统一发票监制章",
      "深圳",
      "国家税务总局监制"
    ],
    "title": "深圳增值税电子专用发票",
    "total": "￥10354.50",
    "total_in_words": "肆仟肆佰玖拾圆整",
    "type": "special"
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
