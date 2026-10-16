# ChangeEnterpriseRealnameAuthentication

功能描述：客户可以进行实名认证变更申请。

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`PUT /v2/customers/realname-auths/enterprise`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --change_type
    required    integer    body    变更类型： 1：个人变企业
  --corp_name
    required    string    body    单位名称。 不能全是数字、特殊字符、空格。
  --customer_id
    required    string    body    客户账号ID。您可以调用查询客户列表接口获取customer_id。
  --identify_type
    required    integer    body    认证方案： 1：单位证件扫描
  --verified_file_url.[N]
    required    array<string>    body    单位证件认证时证件附件的文件URL。 附件地址必须按照顺序填写，先填写单位证件的附件，如果存在单位人员信息，再填写单位人员的身份证附件。 单位证件顺序为： 第1张单位证件照正面， 第2张单位证件照反面， 个人证件顺序为： 第1张个人证件的人像面 第2张个人证件的国徽面 假设不存在法人的情况下，第1张上传的是单位证件正面扫描件abc.023，第2张上传的是单位证件反面扫描件def004，那么上传顺序需要是： abc023 def004 的顺序填写URL（文件名称区分大小写） 证件附件目前仅仅支持jpg、jpeg、bmp、png、gif、pdf格式，单个文件最大不超过10M。 这个URL是相对URL，不需要包含桶名和download目录，只要包含download目录下的子目录和对应文件名称即可。举例如下： 如果上传的证件附件在桶中的位置是： https://bucketname.obs.Endpoint.myhuaweicloud.com/download/abc023.jpg，该字段填写abc023.jpg； 如果上传的证件附件在桶中的位置是： https://bucketname.obs.Endpoint.myhuaweicloud.com/download/test/abc023.jpg，该字段填写test/abc023.jpg。
  --verified_number
    required    string    body    单位证件号码。
  --xaccount_type
    required    string    body    华为分给合作伙伴的平台标识。 该标识的具体值由华为分配。获取方法请参见如何获取xaccountType的取值。
  --certificate_type
    optional    integer    body    单位证件类型： 0：企业营业执照 1：事业单位法人证书 2：社会团体法人登记证书 3：行政执法主体资格证 4：组织机构代码证 99：其他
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

1. 执行 `hcloud BSSINTL ChangeEnterpriseRealnameAuthentication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL ChangeEnterpriseRealnameAuthentication --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "certificate_type": 1,
    "change_type": 1,
    "corp_name": "value",
    "customer_id": "value",
    "enterprise_person": {
      "certifier_role": "value",
      "legel_id_number": "value",
      "legel_name": "value"
    },
    "identify_type": 1,
    "reg_address": "value",
    "reg_country": "value",
    "verified_file_url": [
      {}
    ],
    "verified_number": "value",
    "xaccount_type": "value"
  }
}
```

```bash
hcloud BSSINTL ChangeEnterpriseRealnameAuthentication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
