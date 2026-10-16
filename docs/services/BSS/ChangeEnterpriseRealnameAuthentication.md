# ChangeEnterpriseRealnameAuthentication

客户可以进行实名认证变更申请。

个人客户登录帐号中心通过实名认证变更为企业帐号的方式及流程请参见[这里](https://support.huaweicloud.com/usermanual-account/zh-cn_topic_0103532632.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`PUT /v2/customers/realname-auths/enterprise`
- 全局服务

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
    required    string    body    客户账号ID。您可以调用[查询客户列表](https://support.huaweicloud.com/api-bpconsole/mc_00021.html)接口获取customer_id。
  --identify_type
    required    integer    body    认证方案： 1：单位证件扫描
  --verified_file_url.[N]
    required    array<string>    body    单位证件认证时证件附件的文件URL。 附件地址必须按照顺序填写，先填写单位证件的附件，如果存在单位人员信息，再填写单位人员的身份证附件。 单位证件顺序为： 第1张单位证件照附件， 单位人员的证件顺序为： 第1张个人身份证的人像面 第2张个人身份证的国徽面 以营业执照举例，假设存在法人的情况下，第1张上传的是营业执照扫描件abc.023，第2张是法人的身份证人像面照片def004，第3张是法人的国徽面照片gh007，那么上传顺序需要是： abc023 def004 gh007 的顺序填写URL（文件名称区分大小写） 证件附件目前仅仅支持jpg、jpeg、bmp、png、gif、pdf格式，单个文件最大不超过10M。 这个URL是相对URL，不需要包含桶名和download目录，只要包含download目录下的子目录和对应文件名称即可。举例如下： 如果上传的证件附件在桶中的位置是： https://bucketname.obs.Endpoint.myhuaweicloud.com/download/abc023.jpg，该字段填写abc023.jpg； 如果上传的证件附件在桶中的位置是： https://bucketname.obs.Endpoint.myhuaweicloud.com/download/test/abc023.jpg，该字段填写test/abc023.jpg。
  --verified_number
    required    string    body    单位证件号码。
  --xaccount_type
    required    string    body    华为分给合作伙伴的平台标识。 该标识的具体值由华为分配。获取方法请参见如何获取xaccountType的取值。
  --certificate_type
    optional    integer    body    单位证件类型： 0：企业营业执照1：事业单位法人证书2：社会团体法人登记证书3：行政执法主体资格证4：组织机构代码证99：其他 此参数不携带或携带值为null时，不赋值。
  --enterprise_person.certifier_role
    optional    string    body    认证人角色。 legalPerson ：法人代表。
  --enterprise_person.legel_id_number
    optional    string    body    法人身份证号。
  --enterprise_person.legel_name
    optional    string    body    法人姓名。
  --reg_address
    optional    string    body    实名认证企业注册地址。 此参数不携带或携带值为null时，不赋值；携带值为空串时，赋值空串。
  --reg_country
    optional    string    body    实名认证填写的注册国家。国家的两位字母简码。 例如：注册国家为“中国”请填写“CN”。 此参数不携带或携带值为null时，不赋值；携带值为空串时，赋值空串。
```

## 请求示例

1. 执行 `hcloud BSS ChangeEnterpriseRealnameAuthentication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ChangeEnterpriseRealnameAuthentication --skeleton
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
hcloud BSS ChangeEnterpriseRealnameAuthentication --cli-profile=profileName --cli-jsonInput=request.json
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
