# RecognizeAcceptanceBill

识别承兑汇票中的关键信息, 并以json格式返回结构化结果。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/acceptance-bill`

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
hcloud OCR RecognizeAcceptanceBill --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.issue_date
    string    出票日期。
  result.due_date
    string    汇票到期日。
  result.bill_status
    string    票据状态。
  result.bill_number
    string    票据号码。
  result.issuer_full_name
    string    出票人全称。
  result.issuer_account
    string    出票人账号。
  result.issuer_bank_name
    string    出票人开户银行。
  result.issuer_bank_number
    string    出票人开户行号。
  result.payee_full_name
    string    收款人全称。
  result.payee_account
    string    收款人账号。
  result.payee_bank_name
    string    收款人开户银行。
  result.payee_bank_number
    string    收款人开户行号。
  result.issuance_guarantor_name
    string    出票保证人名称。
  result.issuance_guarantor_address
    string    出票保证人地址。
  result.issuance_guarantor_account
    string    出票保证人账号。
  result.issuance_guarantee_date
    string    出票保证日期。
  result.issuance_guarantor_bank_number
    string    出票保证人开户行行号。
  result.issuance_guarantor_bank_name
    string    出票保证人开户行名称。
  result.amount_in_words
    string    大写票据金额。
  result.amount_in_figures
    string    小写票据金额。
  result.acceptor_full_name
    string    承兑人全称。
  result.acceptor_account
    string    承兑人账号。
  result.acceptor_bank_number
    string    承兑人开户行行号。
  result.acceptor_bank_name
    string    承兑人开户行名称。
  result.contract_number
    string    交易合同号。
  result.assignability
    string    能否转让。
  result.issuer_commitment
    string    出票人承诺。
  result.acceptor_commitment
    string    承兑人承诺。
  result.acceptance_date
    string    承兑日期。
  result.acceptance_guarantor_name
    string    承兑保证人名称。
  result.acceptance_guarantor_address
    string    承兑保证人地址。
  result.acceptance_guarantor_account
    string    承兑保证人账号。
  result.acceptance_guarantee_date
    string    承兑保证日期。
  result.acceptance_guarantor_bank_number
    string    承兑保证人开户行行号。
  result.acceptance_guarantor_bank_name
    string    承兑保证人开户行名称。
  result.issuer_rating_entity
    string    出票人评级主体。
  result.issuer_credit_rating
    string    出票人信用等级。
  result.issuer_rating_due_date
    string    出票人评级到期日。
  result.acceptor_rating_entity
    string    承兑人评级主体。
  result.acceptor_credit_rating
    string    承兑人信用等级。
  result.acceptor_rating_due_date
    string    承兑人评级到期日。
  result.bill_package_number
    string    票据包号。
  result.remarks
    string    备注。
  result.confidence
    object    各个字段的置信度。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "acceptance_date": "20xx-07-10",
    "acceptance_guarantee_date": "xx",
    "acceptance_guarantor_account": "xx",
    "acceptance_guarantor_address": "xx",
    "acceptance_guarantor_bank_name": "xx",
    "acceptance_guarantor_bank_number": "xx",
    "acceptance_guarantor_name": "xx",
    "acceptor_account": "xx",
    "acceptor_bank_name": "XX银行XX分行",
    "acceptor_bank_number": "302121XXX",
    "acceptor_commitment": "本汇票已经承兑，到期无条件付款",
    "acceptor_credit_rating": "xx",
    "acceptor_full_name": "XX银行XX分行",
    "acceptor_rating_due_date": "xx",
    "acceptor_rating_entity": "xx",
    "amount_in_figures": "￥XXX",
    "amount_in_words": "XXX元整",
    "assignability": "可再转让",
    "bill_number": "130212XXX",
    "bill_package_number": "xx",
    "bill_status": "背书待签收",
    "confidence": {
      "acceptance_date": 1,
      "acceptance_guarantee_date": 0,
      "acceptance_guarantor_account": 0,
      "acceptance_guarantor_address": 0,
      "acceptance_guarantor_bank_name": 0,
      "acceptance_guarantor_bank_number": 0,
      "acceptance_guarantor_name": 0,
      "acceptor_account": 0,
      "acceptor_bank_name": 0.9997,
      "acceptor_bank_number": 0.9998,
      "acceptor_commitment": 1,
      "acceptor_credit_rating": 0,
      "acceptor_full_name": 0.9999,
      "acceptor_rating_due_date": 0,
      "acceptor_rating_entity": 0,
      "amount_in_figures": 0.9999,
      "amount_in_words": 0.9998,
      "assignability": 1,
      "bill_number": 1,
      "bill_package_number": 0,
      "bill_status": 0.9997,
      "contract_number": 0,
      "due_date": 0.9999,
      "issuance_guarantee_date": 0,
      "issuance_guarantor_account": 0,
      "issuance_guarantor_address": 0,
      "issuance_guarantor_bank_name": 0,
      "issuance_guarantor_bank_number": 0,
      "issuance_guarantor_name": 0,
      "issue_date": 0.9998,
      "issuer_account": 1,
      "issuer_bank_name": 0.9999,
      "issuer_bank_number": 0.999,
      "issuer_commitment": 0.9998,
      "issuer_credit_rating": 0,
      "issuer_full_name": 1,
      "issuer_rating_due_date": 0,
      "issuer_rating_entity": 0,
      "payee_account": 1,
      "payee_bank_name": 0.9999,
      "payee_bank_number": 0.9999,
      "payee_full_name": 1,
      "remarks": 0
    },
    "contract_number": "xx",
    "due_date": "20xx-01-10",
    "issuance_guarantee_date": "xx",
    "issuance_guarantor_account": "xx",
    "issuance_guarantor_address": "xx",
    "issuance_guarantor_bank_name": "xx",
    "issuance_guarantor_bank_number": "xx",
    "issuance_guarantor_name": "xx",
    "issue_date": "20xx-07-10",
    "issuer_account": "811180XXX",
    "issuer_bank_name": "XX银行股份有限公司XX支行",
    "issuer_bank_number": "302121XXX",
    "issuer_commitment": "本汇票请予以承兑，到期无条件付款",
    "issuer_credit_rating": "xx",
    "issuer_full_name": "XX集团有限公司",
    "issuer_rating_due_date": "xx",
    "issuer_rating_entity": "xx",
    "payee_account": "793201XXX",
    "payee_bank_name": "XX银行股份有限公司XX分行",
    "payee_bank_number": "303124XXX",
    "payee_full_name": "XX有限公司",
    "remarks": "xxx"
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
