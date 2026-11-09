# CreatePersonalRealnameAuth

个人客户可以进行个人实名认证申请。

客户登录帐号中心进行个人实名认证的方式及流程请参见[这里](https://support.huaweicloud.com/usermanual-account/zh-cn_topic_0077914254.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/customers/realname-auths/individual`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --customer_id
    required    string    body    客户账号ID。您可以调用查询客户列表接口获取customer_id。
  --identify_type
    required    integer    body    认证方案： 0：个人证件认证 4：个人银行卡认证
  --name
    required    string    body    姓名。
  --verified_file_url.[N]
    required    array<string>    body    个人证件认证时证件附件的文件URL，该URL地址必须按照顺序填写。以护照举例，譬如护照个人资料页文件名称是abc023，护照入境盖章页是def004，手持护照个人资料页是gh007，那么这个地方需要按照abc023 def004 gh007的顺序填写URL（文件名称区分大小写）。 个人银行卡认证时直接上传一张个人扫脸的图片附件即可。证件附件目前仅仅支持jpg、jpeg、bmp、png、gif、pdf格式，单个文件最大不超过10M。这个URL是相对URL，不需要包含桶名和download目录，只要包含download目录下的子目录和对应文件名称即可。举例如下：如果上传的证件附件在桶中的位置是：https://bucketname.obs.Endpoint.myhuaweicloud.com/download/abc023.jpg，该字段填写abc023.jpg； 如果上传的证件附件在桶中的位置是：https://bucketname.obs.Endpoint.myhuaweicloud.com/download/test/abc023.jpg，该字段填写test/abc023.jpg。
  --verified_number
    required    string    body    证件号码。
  --xaccount_type
    required    string    body    华为分给合作伙伴的平台标识。 该标识的具体值由华为分配。获取方法请参见如何获取xaccountType的取值。
  --bank_card_info.areacode
    optional    string    body    国家/区号码。 例如：0086：中国大陆区号码。
  --bank_card_info.bank_account
    optional    string    body    银行卡账号。 当identifyType为4时，不能为空。 银行账号输入规则：^[0-9a-zA-Z]，可以包含特殊横杠（-）字符。
  --bank_card_info.mobile
    optional    string    body    手机号码。
  --bank_card_info.verification_code
    optional    string    body    验证码。 请调用“发送验证码”接口获取。
  --change_type
    optional    integer    body    变更类型： -1：首次实名认证
  --verified_type
    optional    integer    body    证件类型：3：护照，上传的附件为3张，第1张是护照个人资料页，第2张是，护照入境盖章页，第3张是手持护照个人资料页； 5：港澳通行证，上传的附件为3张，第1张是港澳居民来往内地通行证正面（人像面），第2张是港澳居民来往内地通行证反面，第3张是手持港澳居民来往内地通行证人像面； 6：台湾通行证，上传的附件为3张，第1张是台湾居民来往大陆通行证正面（人像面），第2张是台湾居民来往大陆通行证反面，第3张是手持台湾居民来往大陆通行证人像面； 9：港澳居民居住证，上传的附件为3张，第1张是港澳居民居住证人像面，第2张是，港澳居民居住证国徽面，第3张是手持港澳居民居住证人像面照片； 10：台湾居民居住证，上传的附件为3张，第1张是台湾居民居住证人像面，第2张是台湾居民居住证国徽面，第3张是手持台湾居民居住证人像面照片。当identify_type=0的时候，该字段需要填写，否则忽略该字段的取值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS CreatePersonalRealnameAuth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS CreatePersonalRealnameAuth --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bank_card_info": {
      "areacode": "0086",
      "bank_account": "XXXXXXXXXXXXXXXXX",
      "mobile": "130XXXXXXXX",
      "verification_code": "9XXXX9"
    },
    "change_type": "-1",
    "customer_id": "06a7969058802f0c0f01c00b91846780",
    "identify_type": "0",
    "name": "王XX",
    "verified_file_url": [
      {}
    ],
    "verified_number": "XXXXXXXXXXXXXX",
    "verified_type": "0",
    "xaccount_type": "XXXXXX_IDP"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS CreatePersonalRealnameAuth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_review
    integer    是否需要转人工审核，只有状态码为200才返回该参数： 0：不需要1：需要
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_review": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
