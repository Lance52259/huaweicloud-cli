# ListOnDemandResourceRatings

伙伴在销售平台按照条件查询按需产品的价格。

如果购买该产品的租户享受折扣，可以在查询结果中返回折扣金额以及扣除折扣后的最后成交价。

如果该租户享受多种折扣，系统会优先返回客户享受的商务折扣的折扣金额和最终成交价。

>![](public_sys-resources/icon-caution.gif) **注意：** 
>华为云根据云服务类型、资源类型、云服务区和资源规格四个条件来查询产品，查询时请确认这4个查询条件均输入正确，否则该接口会返回无法找到产品的错误。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/bills/ratings/on-demand-resources`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --product_infos.[N].cloud_service_type
    required    string    body    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。
  --product_infos.[N].id
    required    string    body    ID标识，同一次询价中不能重复，用于标识返回询价结果和请求的映射关系。
  --product_infos.[N].region
    required    string    body    云服务区编码，例如：“cn-north-1”。
  --product_infos.[N].resource_spec
    required    string    body    云服务类型的资源规格，部分云服务类型和资源规格举例如下： 弹性云服务器：根据操作系统类型在云服务器规格的ID后添加“.win”或“.linux”，例如“s2.small.1.linux”。云服务器规格的ID字段，您可以调用查询规格详情和规格扩展信息列表接口获取。 带宽：12_bgp：动态BGP按流量计费带宽12_sbgp：静态BGP按流量计费带宽19_bgp：动态BGP按带宽计费带宽19_sbgp：静态BGP按带宽计费带宽19_share：按带宽计费共享带宽 IP：5_bgp：动态BGP公网IP5_sbgp：静态BGP公网IP 云硬盘：SATA：普通IO云硬盘SAS：高IO云硬盘GPSSD：通用型SSD云硬盘SSD：超高IO云硬盘
  --product_infos.[N].resource_type
    required    string    body    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。 ResourceType是CloudServiceType中的一种资源，CloudServiceType由多种ResourceType组合提供。
  --product_infos.[N].subscription_num
    required    integer    body    订购数量。
  --product_infos.[N].usage_factor
    required    string    body    使用量因子编码，大小写不敏感，取值和话单中的使用量因子一致，云服务和使用量因子对应关系举例如下： 云服务器：Duration云硬盘：Duration弹性IP：Duration带宽：Duration或upflow市场镜像：Duration 您可以调用查询使用量类型列表接口获取响应参数表3中参数code的取值，即每种云服务对应的计费因子。
  --product_infos.[N].usage_measure_id
    required    integer    body    使用量度量单位， 例如按小时询价，使用量值为1，使用量单位为小时。
  --product_infos.[N].usage_value
    required    number    body    使用量值。 例如按小时询价，使用量值为1，使用量单位为小时。
  --project_id
    required    string    body    项目ID。  说明： 使用客户Token，可以调用[通过assume_role方式获取用户token](https://support.huaweicloud.com/api-iam/iam_30_0003.html)接口获取“regionId”的取值对应的“project id”。具体请参见[如何将合作伙伴Token置换为客户Token](https://support.huaweicloud.com/bpconsole_faq/bpconsole_apifaq_00001.html)的步骤2。IAM子用户调用此接口，需要IAM主账号授权，具体请参考[创建用户组并授权](https://support.huaweicloud.com/usermanual-iam/iam_03_0001.html)。
  --inquiry_precision
    optional    integer    body    查询价格结果的精度模式。 0：询价结果默认精度截取，即最长保留到元后6位小数点，如0.000001元1：询价结果保留10位精度，即最长保留到元后10位小数点，如1.0000000001元  说明： 如果询价结果只到元后2位或者3位，那么价格也只到元后2位或者3位，不管传0或者传1都一样，只有询价结果到了小数点后面6位以上，传0和传1才有区别。
  --product_infos.[N].available_zone
    optional    string    body    可用区标识。此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --product_infos.[N].resource_size
    optional    integer    body    资源容量大小，例如购买的卷大小或带宽大小。 线性产品时该参数不能为空。线性产品为包括硬盘，带宽等在订购时需要指定大小的产品。例如硬盘在订购时需选择10G、20G等不同大小。非线性产品时此参数不携带或者携带值为null时，不作为筛选条件。
  --product_infos.[N].size_measure_id
    optional    integer    body    资源容量度量标识，枚举值如下： 15：Mbps（购买带宽时使用）17：GB（购买云硬盘时使用）14：个（次） 线性产品时该参数不能为空。线性产品为包括硬盘，带宽等在订购时需要指定大小的产品。例如硬盘在订购时需选择10G、20G等不同大小。非线性产品时此参数不携带或者携带值为null时，不作为筛选条件。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ListOnDemandResourceRatings --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListOnDemandResourceRatings --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "inquiry_precision": 0,
    "product_infos": [
      {
        "available_zone": "xxxxx",
        "cloud_service_type": "hws.service.type.obs",
        "id": "xxxxx",
        "region": "cn-north-1",
        "resource_size": 0,
        "resource_spec": "xxxxx",
        "resource_type": "hws.resource.type.vm",
        "size_measure_id": 14,
        "subscription_num": 1,
        "usage_factor": "xxxxx",
        "usage_measure_id": 0,
        "usage_value": 5
      }
    ],
    "project_id": "xxxxx"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ListOnDemandResourceRatings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  amount
    number    折扣的金额。
  discount_amount
    number    优惠额（官网价和总价的差）。
  official_website_amount
    number    按需产品的官网价。
  measure_id
    integer    度量单位标识。 1：元
  currency
    string    币种。 CNY：人民币。 值为空代表人民币。
  product_rating_results.[N].id
    string    同一次询价中不能重复，用于标识返回询价结果和请求的映射关系。
  product_rating_results.[N].product_id
    string    按需产品的ID。
  product_rating_results.[N].amount
    number    折扣的金额。
  product_rating_results.[N].discount_amount
    number    优惠额（官网价和总价的差）。
  product_rating_results.[N].official_website_amount
    number    按需产品的官网价。
  product_rating_results.[N].measure_id
    integer    度量单位标识。 1：元
  product_rating_results.[N].discount_rating_results.[N].discount_id
    string    优惠标识ID。
  product_rating_results.[N].discount_rating_results.[N].discount_type
    integer    折扣优惠类型。商务授权折扣：605(华为云BE场景下的合同商务折扣)、伙伴授予折扣：606(分销商BE场景下的合同商务折扣)、伙伴设置折扣：607(合作伙伴设置折扣-折扣率)
  product_rating_results.[N].discount_rating_results.[N].amount
    number    折扣的金额。
  product_rating_results.[N].discount_rating_results.[N].measure_id
    integer    度量单位标识。 1：元
  product_rating_results.[N].discount_rating_results.[N].discount_name
    string    折扣名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "amount": 8.128,
  "currency": "CNY",
  "discount_amount": 0,
  "measure_id": 1,
  "official_website_amount": 8.128,
  "product_rating_results": [
    {
      "amount": 5.48,
      "discount_amount": 0,
      "discount_rating_results": [],
      "id": "1",
      "measure_id": 1,
      "official_website_amount": 5.48,
      "product_id": "00301-243025-0--0_merge"
    },
    {
      "amount": 0.028,
      "discount_amount": 0,
      "discount_rating_results": [],
      "id": "2",
      "measure_id": 1,
      "official_website_amount": 0.028,
      "product_id": "00301-290407774-0--1"
    },
    {
      "amount": 0.06,
      "discount_amount": 0,
      "discount_rating_results": [],
      "id": "3",
      "measure_id": 1,
      "official_website_amount": 0.06,
      "product_id": "00301-238601-0--0_merge"
    },
    {
      "amount": 2.56,
      "discount_amount": 0,
      "discount_rating_results": [],
      "id": "4",
      "measure_id": 1,
      "official_website_amount": 2.56,
      "product_id": "00301-290407706-0--1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
