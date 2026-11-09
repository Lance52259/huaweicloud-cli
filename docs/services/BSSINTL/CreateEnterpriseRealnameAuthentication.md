# CreateEnterpriseRealnameAuthentication

功能描述：企业客户可以进行企业实名认证申请。

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v2/customers/realname-auths/enterprise`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --corp_name
    required    string    body    单位名称。 不能全是数字、特殊字符、空格。
  --customer_id
    required    string    body    客户账号ID。您可以调用查询客户列表接口获取customer_id。
  --identify_type
    required    integer    body    认证方案。 1：单位证件认证
  --verified_file_url.[N]
    required    array<string>    body    单位证件认证时证件附件的文件URL。附件地址必须按照顺序填写，先填写单位证件的附件，如果请求中填写了单位人员信息，再填写单位人员的身份证附件。 单位证件顺序为： 第1张单位证件照正面， 第2张单位证件照反面， 个人证件顺序为： 第1张个人证件的人像面 第2张个人证件的国徽面 假设不存在法人的情况下，第1张上传的是单位证件正面扫描件abc.023，第2张上传的是单位证件反面扫描件def004，那么上传顺序需要是： abc023 def004 文件名称区分大小写。 证件附件目前仅仅支持jpg、jpeg、bmp、png、gif、pdf格式，单个文件最大不超过10M。这个URL是相对URL，不需要包含桶名和download目录，只要包含download目录下的子目录和对应文件名称即可。举例如下：如果上传的证件附件在桶中的位置是：https://bucketname.obs.Endpoint.myhuaweicloud.com/download/abc023.jpg，该字段填写abc023.jpg； 如果上传的证件附件在桶中的位置是：https://bucketname.obs.Endpoint.myhuaweicloud.com/download/test/abc023.jpg，该字段填写test/abc023.jpg。
  --verified_number
    required    string    body    单位证件号码。
  --xaccount_type
    required    string    body    华为分给合作伙伴的平台标识。 该标识的具体值由华为分配。获取方法请参见如何获取xaccountType的取值。
  --certificate_type
    optional    integer    body    单位证件类型： 0：企业营业执照1：事业单位法人证书2：社会团体法人登记证书3：行政执法主体资格证4：组织机构代码证99：其他
  --enterprise_person.certifier_role
    optional    string    body    认证人角色。 legalPerson ：法人代表。
  --enterprise_person.legel_id_number
    optional    string    body    法人身份证号。
  --enterprise_person.legel_name
    optional    string    body    法人姓名。
  --reg_address
    optional    string    body    实名认证企业注册地址。
  --reg_country
    optional    string    body    实名认证填写的注册国家。国家的两位字母简码。 例如：注册国家为“中国”请填写“CN”。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSSINTL CreateEnterpriseRealnameAuthentication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL CreateEnterpriseRealnameAuthentication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "certificate_type": "0",
    "corp_name": "XXX有限公司",
    "customer_id": "06a7969058802f0c0f01c00b91846780",
    "enterprise_person": {
      "certifier_role": "legalPerson",
      "legel_id_number": "3713xx1986xxxxxxxx",
      "legel_name": "wangmoumou"
    },
    "identify_type": "1",
    "reg_address": "香港",
    "reg_country": "CN",
    "verified_file_url": [
      {}
    ],
    "verified_number": "XXXXXXXXXXXX",
    "xaccount_type": "XXXXX_IDP"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSSINTL CreateEnterpriseRealnameAuthentication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_review
    integer    是否需要转人工审核，只有状态码为200才返回该参数。 0：不需要1：需要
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
