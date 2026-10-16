# RecognizeInvoiceVerification

发票验真服务支持10种增值税发票的信息核验，包括增值税专用发票、增值税普通发票、增值税普通发票（卷式）、增值税电子专用发票、增值税电子普通发票、增值税电子普通发票（通行费）、二手车销售统一发票、机动车销售统一发票、区块链电子发票、全电发票，支持返回票面的全部信息。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section16)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/invoice-verification`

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
  --code
    required    string    body    发票代码。发票种类为全电发票时，该参数须为空字符串。
  --issue_date
    required    string    body    发票日期格式YYYY-MM-DD
  --number
    required    string    body    发票号码
  --check_code
    optional    string    body    校验码后六位。
    - 以下种类发票，参数不可为空
    
      增值税普通发票、增值税电子普通发票、增值税普通发票（卷式）、增值税电子普通发票（通行费）、区块链电子发票。
    
    - 区块链电子发票需要填写5位校验码。
  --subtotal_amount
    optional    string    body    合计金额。和票据上的金额的有效数字保持一致，例如票据上的金额为88.00，则需要输入字符串为“88.00”，才能验真成功。如果输入“88”或“88.0”可能会产生"result_code": "1010", " Parameter error."报错。
    
    - 以下种类发票，参数不可为空
    
      增值税专用发票、增值税电子专用发票、机动车销售统一发票、二手车销售统一发票、区块链电子发票、全电发票。
    
    - 填写发票合计金额（不含税）
    
      增值税专用发票、增值税电子专用发票、机动车销售统一发票、区块链电子发票。
    
    - 填写发票车价合计
    
      二手车发票。
    
    - 填写发票合计金额
    
      全电发票。
    
    - 填写票价或者退票费
    
      全电发票（铁路电子客票）
```

## 请求示例

1. 执行 `hcloud OCR RecognizeInvoiceVerification --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeInvoiceVerification --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "check_code": "value",
    "code": "value",
    "issue_date": "value",
    "number": "value",
    "subtotal_amount": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeInvoiceVerification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    object    调用成功时表示调用结果，详情参见[响应参数](https://support.huaweicloud.com/api-ocr/ocr_03_0134.html#ocr_03_0134__table266mcpsimp)。
    
    调用失败时无此字段。
    依据发票类型不同，返回参数不同。
    - 增值税发票
      含增值税专用发票、增值税普通发票、增值税普通发票（卷式）、增值税电子专用发票、增值税电子普通发票、增值税电子普通发票（通行费）、区块链电子发票。
    - 机动车销售统一发票
    - 二手车销售统一发票
    - 航空运输电子客票行程单
    - 铁路电子客票
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "buyer_address": "",
    "buyer_bank": "",
    "buyer_id": "914xxxx0192xxxxx00",
    "buyer_name": "xxx公司",
    "check_code": "79803688040374606000",
    "code": "031001900204",
    "deductible_toll": "N",
    "issue_date": "20200809",
    "issuer": "",
    "items": [
      {
        "amount": "1400.00",
        "end_date": "",
        "license_plate_number": "",
        "name": "",
        "quantity": "1",
        "specification": "",
        "start_date": "",
        "tax": "***",
        "tax_rate": "免税",
        "unit": "1",
        "unit_price": "1400.00",
        "vehicle_type": ""
      }
    ],
    "machine_number": "661814241000",
    "number": "12528000",
    "receiver": "",
    "remarks": "3091",
    "result_code": "1000",
    "result_message": "The invoice verification information is consistent with the tax authority’s information.",
    "reviewer": "",
    "seller_address": "xx市xx区xx镇xx路xx号 021-xxxx1000",
    "seller_bank": "xx银行xx支行310xxxxxxxxx00000000",
    "seller_id": "913101177858977000",
    "seller_name": "xxx投资发展有限公司",
    "status": "valid",
    "subtotal_amount": "1400.00",
    "subtotal_tax": "0.00",
    "total": "1400.00",
    "total_in_words": "壹仟肆佰元整",
    "type": "vat_normal"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIS.0118",
  "error_msg": "Service request error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
