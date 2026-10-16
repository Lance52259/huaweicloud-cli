# RecognizeAutoClassification

检测定位图片上指定要识别的票证（票据、证件或其他文字载体），并对其进行结构化识别。接口以列表形式返回图片上要识别票证的位置坐标、结构化识别的内容以及对应的类别。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section3)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。
计费次数说明：
只对识别成功的票证进行计费，识别失败的票证不计费。例如图片中包含三张票证，有两张识别成功，一张识别失败，此时接口计费两次。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/auto-classification`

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
  --detect_seal
    optional    boolean    body    检测印章开关，开启时则返回单张票证是否含有印章，否则不返回是否含有印章。可选值包括：
    - true：开启检测票证是否含有印章功能。
    
    - false：关闭检测票证是否含有印章功能。
    > 说明：
    - 该功能仅检测判断有无印章，不返回印章具体内容。
  --extended_parameters
    optional    object    body    可指定需要识别票证的传入参数，具体参数可参考各票证API文档。若不指定则默认传入image 。
    当前版本支持票证类型如下：
    - vat_invoice：增值税发票
    
    - quota_invoice：定额发票
    
    - taxi_invoice：出租车票
    
    - train_ticket：火车票
    
    - flight_itinerary：飞机行程单
    
    - toll_invoice：车辆通行费发票
    
    - mvs_invoice：机动车销售发票
    
    - id_card：身份证
    
    - passport：护照
    
    - driver_license：驾驶证
    
    - vehicle_license：行驶证
    
    - transportation_license：道路运输证
    
    - bankcard：银行卡
    
    - bus_ship_ticket：车船票
    
    - ride_hailing_itinerary：网约车行程单
    
    - machine_printed_invoice：通用机打发票
    > 说明：
    - 若指定票证参数填写错误会导致该票证识别错误，会提示"AIS.0101":"The input parameter is invalid."报错。
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片、PDF、OFD文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF、PDF、OFD格式,OFD格式数据仅支持增值税发票服务。
    
    图片文件Base64编码字符串，点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)查看详细获取方式。
  --pdf_page_number
    optional    integer    body    指定PDF页码识别。传入该参数时，则识别指定页码的内容。如果不传该参数，则默认识别第1页。
    
    > 说明：
    
    - 如果需要指定PDF页码识别，请通过该参数传入页码。目前不支持通过extended_parameters参数指定票证PDF页码。
  --type_list.[N]
    optional    array<string>    body    票证类型，目前支持：
    - >-
      vat_invoice: 增值税发票
    - >-
      taxi_invoice: 出租车票
    - >-
      vat_invoice_sales_list：增值税发票销货清单
    - >-
      flight_itinerary: 飞机行程单
    - >-
      mvs_invoice: 机动车销售统一发票
    - >-
      id_card_portrait_side: 身份证头像面
    - >-
      driver_license_front: 驾驶证主页
    - >-
      vehicle_license_front: 行驶证主页
    - >-
      transportation_license: 道路运输证
    - >-
      quota_invoice: 定额发票
    - >-
      train_ticket: 火车票
    - >-
      toll_invoice: 车辆通行费发票
    - >-
      passport: 护照
    - >-
      id_card_emblem_side: 身份证国徽面
    - >-
      driver_license_back: 驾驶证副页
    - >-
      vehicle_license_back: 行驶证副页
    - >-
      bankcard: 银行卡
    - >-
      bus_ship_ticket：车船票
    - >-
      ride_hailing_itinerary：网约车行程单
    - >-
      machine_printed_invoice：通用机打发票
  --url
    optional    string    body    与image二选一。
    
    单个图片、PDF、OFD文件其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF、PDF、OFD格式,OFD格式数据仅支持增值税发票服务。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeAutoClassification --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeAutoClassification --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "detect_seal": true,
    "extended_parameters": "value",
    "image": "value",
    "pdf_page_number": 1,
    "type_list": [
      {}
    ],
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeAutoClassification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].status.error_code
    string    指示各对应票证的状态码
  result.[N].status.error_msg
    string    指示各对应票证的状态信息
  result.[N].content
    object    对应票证具体结构化识别的结果。
  result.[N].type
    string    对应票证的类别。
  result.[N].location.[N].[N]
    array<integer>    文字块的区域位置信息
  result.[N].seal_mark
    boolean    对应票证中是否含有印章。可选值包括：
    -  true：该票证中含有印章。
    -  false：该票证中不含有印章。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "content": {
        "city": "台州市",
        "code": "133101982501",
        "confidence": {
          "city": 0.9999,
          "code": 0.9344,
          "currency": 0.9999,
          "departure_date": 0.9992,
          "departure_station": 0.9984,
          "departure_time": 0.964,
          "destination_station": 0.9232,
          "id_number": 0.9752,
          "name": 0.9024,
          "number": 0.9864,
          "province": 0.9999,
          "title": 0.322,
          "total_amount": 0.9992
        },
        "currency": "RMB",
        "departure_date": "2020年12月02日",
        "departure_station": "黄岩站",
        "departure_time": "20:00",
        "destination_station": "温岭火车",
        "id_number": "331021xxxxxx3018",
        "name": "鲁xx",
        "number": "00462506",
        "province": "浙江省",
        "title": "台州市xxx经营有限公司汽车客运机1打310",
        "total_amount": "9.00"
      },
      "location": [
        [
          10,
          11
        ],
        [
          607,
          9
        ],
        [
          608,
          244
        ],
        [
          9,
          247
        ]
      ],
      "seal_mark": true,
      "status": {
        "error_code": "AIS.0000",
        "error_msg": "Succeeded."
      },
      "type": "bus_ship_ticket"
    },
    {
      "content": {
        "date": "2020-06-28",
        "date_end": "2020-06-24",
        "date_start": "2020-06-19",
        "items_list": [
          {
            "amount": "166.90",
            "city": "北京市",
            "departure": "xxxx有限公司-西门",
            "destination": "北家路一区",
            "dropoff_time": "",
            "mileage": "45",
            "pickup_time": "06-19 21:37 周五",
            "provider": "",
            "remarks": "",
            "serial_number": "1",
            "time_order": "",
            "vehicle_type": "快车"
          },
          {
            "amount": "144.10",
            "city": "北京市",
            "departure": "xxxx有限公司-西门",
            "destination": "北家路一区",
            "dropoff_time": "",
            "mileage": "34.48",
            "pickup_time": "06-24 21:46 周三",
            "provider": "",
            "remarks": "",
            "serial_number": "2",
            "time_order": "",
            "vehicle_type": "快车"
          }
        ],
        "itineraries": "2",
        "phone_number": "17xxxx99344",
        "title": "滴滴出行-行程单",
        "total": "351.40"
      },
      "location": [
        [
          70,
          330
        ],
        [
          560,
          330
        ],
        [
          559,
          558
        ],
        [
          70,
          557
        ]
      ],
      "seal_mark": true,
      "status": {
        "error_code": "AIS.0000",
        "error_msg": "Succeeded."
      },
      "type": "ride_hailing_itinerary"
    },
    {
      "content": {},
      "location": [
        [
          816,
          103
        ],
        [
          2125,
          103
        ],
        [
          2125,
          978
        ],
        [
          816,
          978
        ]
      ],
      "seal_mark": false,
      "status": {
        "error_code": "AIS.0104",
        "error_msg": "The image is not supported or the image quality is poor."
      },
      "type": "quota_invoice"
    }
  ]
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
