# RecognizeFlightItinerary

识别飞机行程单中的文字信息，并返回识别的结构化结果。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section20)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。
说明：
如果图片中包含多张卡证票据，请调用[智能分类识别](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=OCR&api=AutoClassification)服务。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/flight-itinerary`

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
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    
    图片文件Base64编码字符串，点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)查看详细获取方式。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

```bash
hcloud OCR RecognizeFlightItinerary --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.serial_number
    string    印刷序号。
  result.passenger_name
    string    旅客姓名。
  result.id_number
    string    有效身份证件号码。
  result.endorsements_restrictions
    string    备注。
  result.order_number
    string    订单号。
  result.fare
    string    票价。
  result.caac_development_fund
    string    民航（CAAC)发展基金。
  result.fuel_surcharge
    string    燃油附加费。
  result.other_taxes
    string    其他税费。
  result.total
    string    合计。
  result.e_ticket_number
    string    电子客票号码。
  result.check_code
    string    验证码。
  result.reference_information
    string    提示信息。
  result.insurance
    string    保险费。
  result.agent_code
    string    销售单位代号。
  result.issue_organization
    string    填开单位。
  result.issue_date
    string    填开日期。
  result.tax
    string    增值税税额
  result.tax_rate
    string    增值税税率
  result.buyer_name
    string    购买方名称
  result.buyer_id
    string    购买方纳税人识别号
  result.number
    string    发票号码
  result.international_flag
    string    国内国际标签
  result.issue_status
    string    开具状态
  result.gp_number
    string    gp单号。
  result.itinerary_list.[N].departure_station
    string    始发站。
  result.itinerary_list.[N].destination_station
    string    目的站。
  result.itinerary_list.[N].carrier
    string    承运人。
  result.itinerary_list.[N].flight
    string    航班号。
  result.itinerary_list.[N].cabin_class
    string    座位等级。
  result.itinerary_list.[N].date
    string    日期。
  result.itinerary_list.[N].time
    string    时间。
  result.itinerary_list.[N].fare_basis
    string    客票类别。
  result.itinerary_list.[N].effective_date
    string    客票生效日期。
  result.itinerary_list.[N].expiry_date
    string    有效截止日期。
  result.itinerary_list.[N].baggage_allowance
    string    免费行李。
  result.confidence
    object    相关字段的置信度信息，取值范围0~1。
    
    置信度越大，表示本次识别的对应字段的可靠性越高，在统计意义上，置信度越大，准确率越高。
    置信度由算法给出，不直接等价于对应字段的准确率。
    
    > 说明：
    
    - （1）置信度中的相关字段均与返回值中的相关字段一一对应；
    
    - （2）置信度中的itinerary_list的顺序与返回值中的itinerary_list的顺序是一致的。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "agent_code": "SHA777  08677265",
    "buyer_id": "",
    "buyer_name": "",
    "caac_development_fund": "CN 100.00",
    "check_code": "4122",
    "confidence": {
      "agent_code": 0.9913,
      "buyer_id": "0,",
      "buyer_name": "0,",
      "caac_development_fund": 0.993,
      "check_code": 0.9985,
      "e_ticket_number": 0.9631,
      "endorsements_restrictions": 0.998,
      "fare": 0.9882,
      "fuel_surcharge": 0.9968,
      "id_number": 0.9836,
      "insurance": 0.7749,
      "international_flag": "0,",
      "issue_date": 0.9936,
      "issue_organization": 0.7142,
      "issue_status": "0,",
      "itinerary_list": [
        {
          "baggage_allowance": 0.9897,
          "cabin_class": 0.8744,
          "carrier": 0.9677,
          "date": 0.9993,
          "departure_station": 0.9179,
          "destination_station": 0.9577,
          "effective_date": 0,
          "expiry_date": 0,
          "fare_basis": 0.4006,
          "flight": 0.9957,
          "time": 0.9978
        },
        {
          "baggage_allowance": 0.5265,
          "cabin_class": 0.4239,
          "carrier": 0.9763,
          "date": 0.76,
          "departure_station": 0.9351,
          "destination_station": 0.9844,
          "effective_date": 0,
          "expiry_date": 0,
          "fare_basis": 0.4353,
          "flight": 0.7453,
          "time": 0.7311
        }
      ],
      "number": "0,",
      "other_taxes": 0,
      "passenger_name": 0.9851,
      "reference_information": 0.8408,
      "serial_number": 0.9993,
      "tax": "0,",
      "tax_rate": "0,",
      "total": 0.9999
    },
    "e_ticket_number": "7318230329982",
    "endorsements_restrictions": "Q/不得签转/退改收费",
    "fare": "CNY 2340.00",
    "fuel_surcharge": "YQ EXEMPT",
    "gp_number": "",
    "id_number": "G35018300",
    "insurance": "XXX",
    "international_flag": "",
    "issue_date": "2017-12-27",
    "issue_organization": "中国东方航空股份有限公司（95530 南州中心",
    "issue_status": "",
    "itinerary_list": [
      {
        "baggage_allowance": "广州",
        "cabin_class": "B",
        "carrier": "东航",
        "date": "2017-12-27",
        "departure_station": "T2上海虹桥",
        "destination_station": "广州",
        "effective_date": "",
        "expiry_date": "",
        "fare_basis": "B",
        "flight": "MU5393",
        "time": "13:00"
      },
      {
        "baggage_allowance": "20K",
        "cabin_class": "B",
        "carrier": "T2东航",
        "date": "2017-12-29",
        "departure_station": "上海虹桥",
        "destination_station": "T2东航",
        "effective_date": "",
        "expiry_date": "",
        "fare_basis": "B",
        "flight": "MU5312",
        "time": "16:30"
      }
    ],
    "number": "",
    "other_taxes": "",
    "passenger_name": "WANG/FEI",
    "reference_information": "白云机场起飞前45分停办值机",
    "serial_number": "12741641220",
    "tax": "",
    "tax_rate": "",
    "total": "CNY 2440.00"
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
