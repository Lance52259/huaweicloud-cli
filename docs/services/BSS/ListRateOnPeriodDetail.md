# ListRateOnPeriodDetail

伙伴在销售平台按照条件查询包年/包月产品开通时候的价格。

如果购买该产品的客户享受折扣，可以在查询结果中返回折扣金额以及扣除折扣后的最后成交价。

如果该客户享受多种折扣，系统会返回每种折扣的批价结果。如果客户在下单的时候选择自动支付，则系统会优先应用商务折扣的批价结果。

>![](public_sys-resources/icon-caution.gif) **注意：** 
>华为云根据云服务类型、资源类型、云服务区和资源规格四个条件来查询产品，查询时请确认这4个查询条件均输入正确，否则该接口会返回无法找到产品的错误。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/bills/ratings/period-resources/subscribe-rate`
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
  --product_infos.[N].period_num
    required    integer    body    订购包年/包月产品的周期数。
  --product_infos.[N].period_type
    required    integer    body    订购包年/包月产品的周期类型。 0：天2：月3：年4：小时
  --product_infos.[N].region
    required    string    body    云服务区编码，例如：“cn-north-1”。具体请参见地区和终端节点对应云服务的“区域”列的值。
  --product_infos.[N].resource_spec
    required    string    body    云服务类型的资源规格，部分云服务类型和资源规格举例如下： 弹性云服务器：根据操作系统类型在云服务器规格的ID后添加“.win”或“.linux”，例如“s2.small.1.linux”。云服务器规格的ID字段，您可以调用查询规格详情和规格扩展信息列表接口获取。 带宽：12_bgp：动态BGP按流量计费带宽12_sbgp：静态BGP按流量计费带宽19_bgp：动态BGP按带宽计费带宽19_sbgp：静态BGP按带宽计费带宽19_share：按带宽计费共享带宽 IP：5_bgp：动态BGP公网IP5_sbgp：静态BGP公网IP 云数据库：云数据库的资源规格信息，您可以调用查询数据库规格接口获取。 分布式缓存服务：分布式缓存服务的资源规格信息，您可以调用查询产品规格接口获取。
  --product_infos.[N].resource_type
    required    string    body    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。 ResourceType是CloudServiceType中的一种资源，CloudServiceType由多种ResourceType组合提供。
  --product_infos.[N].subscription_num
    required    integer    body    订购包年/包月产品的数量。
  --project_id
    required    string    body    项目ID。  说明： 获取方法： 步骤1：调用IAM获取委托Token接口，获取客户Token。步骤2：参见如何将合作伙伴Token置换为客户Token的步骤2，获取项目ID。IAM子用户调用此接口，需要IAM主账号授权，具体请参考创建用户组并授权。
  --product_infos.[N].available_zone
    optional    string    body    可用区标识，例如：“cn-north-1a”，大小写不敏感。具体请参见地区和终端节点可用分区的“可用分区名称”列的值。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --product_infos.[N].fee_installment_mode
    optional    string    body    费用分期模式。HALF_PAY：半付 ZERO_PAY：零付 NA：不支持费用分期模式。说明：此参数不携带或携带值为空串或携带值为null时，默认值为“NA”。暂只支持CloudPond产品。
  --product_infos.[N].resource_size
    optional    integer    body    资源容量大小，例如购买的卷大小或带宽大小。 线性产品时该参数不能为空。线性产品为包括硬盘，带宽等在订购时需要指定大小的产品。例如硬盘在订购时需选择10G、20G等不同大小。非线性产品时此参数不携带或者携带值为null时，不作为筛选条件。
  --product_infos.[N].size_measure_id
    optional    integer    body    资源容量度量标识。 15：Mbps（购买带宽时使用）17：GB（购买云硬盘时使用）14：个 线性产品时该参数必填。线性产品为包括硬盘，带宽等在订购时需要指定大小的产品。例如硬盘在订购时需选择10G、20G等不同大小。 非线性产品时此参数不携带或者携带值为null时，不作为筛选条件。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ListRateOnPeriodDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListRateOnPeriodDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "product_infos": [
      {
        "available_zone": "xxxxx",
        "cloud_service_type": "hws.service.type.obs",
        "fee_installment_mode": "HALF_PAY",
        "id": "xxxxx",
        "period_num": 0,
        "period_type": 0,
        "region": "xxxxx",
        "resource_size": 0,
        "resource_spec": "xxxxx",
        "resource_type": "hws.resource.type.vm",
        "size_measure_id": 14,
        "subscription_num": 0
      }
    ],
    "project_id": "xxxxx"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ListRateOnPeriodDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  official_website_rating_result.official_website_amount
    number    包年/包月产品的官网价。
  official_website_rating_result.installment_official_website_amount
    string    分期金额的官网价。  说明： 暂只支持CloudPond产品。
  official_website_rating_result.installment_period_type
    integer    分期付款的周期类型。 2：月 3：年  说明： 暂只支持CloudPond产品。
  official_website_rating_result.measure_id
    integer    价格度量单位标识。 1：元
  official_website_rating_result.product_rating_results.[N].id
    string    ID标识，来源于请求中的ID。
  official_website_rating_result.product_rating_results.[N].product_id
    string    包年/包月产品的ID。
  official_website_rating_result.product_rating_results.[N].official_website_amount
    number    包年/包月产品的官网价。
  official_website_rating_result.product_rating_results.[N].measure_id
    integer    价格度量单位标识。 1：元
  official_website_rating_result.product_rating_results.[N].installment_official_website_amount
    string    分期金额的官网价。  说明： 暂只支持CloudPond产品。
  official_website_rating_result.product_rating_results.[N].installment_period_type
    integer    分期付款的周期类型。 2：月 3：年 说明： 暂只支持CloudPond产品。
  optional_discount_rating_results.[N].discount_id
    string    折扣优惠ID。
  optional_discount_rating_results.[N].amount
    number    总额，即最终优惠后的金额。 amount= official_website_amount - discountAmount。
  optional_discount_rating_results.[N].official_website_amount
    number    包年/包月产品的官网价。
  optional_discount_rating_results.[N].discount_amount
    number    可选折扣优惠额，如商务折扣、伙伴折扣、促销折扣和折扣券选用时的优惠额。
  optional_discount_rating_results.[N].measure_id
    integer    价格度量单位标识。 1：元
  optional_discount_rating_results.[N].discount_type
    integer    折扣优惠类型。商务授权折扣：605(华为云BE场景下的合同商务折扣)、伙伴授予折扣：606(分销商BE场景下的合同商务折扣)、伙伴设置折扣：607(合作伙伴设置折扣-折扣率)
  optional_discount_rating_results.[N].discount_name
    string    折扣名称。
  optional_discount_rating_results.[N].best_offer
    integer    是否为最优折扣。 0：不是最优折扣，为缺省值。1：是最优折扣最优折扣：在商务折扣、伙伴折扣中选择（优惠金额最大的折扣为最优，优惠金额相等则按此顺序排优先级），促销折扣，折扣券不参与最优折扣的计算。
  optional_discount_rating_results.[N].product_rating_results.[N].id
    string    ID标识，来源于请求中的ID。
  optional_discount_rating_results.[N].product_rating_results.[N].product_id
    string    包年/包月产品的ID。
  optional_discount_rating_results.[N].product_rating_results.[N].amount
    number    总额，即最终优惠后的金额。 amount= official_website_amount - discountAmount。
  optional_discount_rating_results.[N].product_rating_results.[N].official_website_amount
    number    包年/包月产品的官网价。
  optional_discount_rating_results.[N].product_rating_results.[N].discount_amount
    number    可选折扣优惠额，如商务折扣、伙伴折扣、促销折扣和折扣券选用时的优惠额。
  optional_discount_rating_results.[N].product_rating_results.[N].measure_id
    integer    价格度量单位标识。 1：元
  optional_discount_rating_results.[N].product_rating_results.[N].installment_official_website_amount
    string    分期金额的官网价。  说明： 暂只支持CloudPond产品。
  optional_discount_rating_results.[N].product_rating_results.[N].installment_official_discount_amount
    string    分期金额的折扣价。  说明： 暂只支持CloudPond产品。
  optional_discount_rating_results.[N].product_rating_results.[N].installment_amount
    string    分期金额的成交价。  说明： 分期金额的成交价=分期金额的官网价-分期金额的折扣价。暂只支持CloudPond产品。
  optional_discount_rating_results.[N].product_rating_results.[N].installment_period_type
    integer    分期付款的周期类型。 2：月 3：年 说明： 暂只支持CloudPond产品。
  optional_discount_rating_results.[N].installment_official_website_amount
    string    分期金额的官网价。  说明： 暂只支持CloudPond产品。
  optional_discount_rating_results.[N].installment_official_discount_amount
    string    分期金额的折扣价。  说明： 暂只支持CloudPond产品。
  optional_discount_rating_results.[N].installment_amount
    string    分期金额的成交价。  说明： 分期金额的成交价=分期金额的官网价-分期金额的折扣价。暂只支持CloudPond产品。
  optional_discount_rating_results.[N].installment_period_type
    integer    分期付款的周期类型。 2：月 3：年 说明： 暂只支持CloudPond产品。
  currency
    string    币种。 CNY：人民币。 值为空代表人民币。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currency": "CNY",
  "official_website_rating_result": {
    "installment_official_website_amount": "1003.33",
    "installment_period_type": 2,
    "measure_id": 1,
    "official_website_amount": 3059.13,
    "product_rating_results": [
      {
        "id": "1",
        "installment_official_website_amount": null,
        "installment_period_type": null,
        "measure_id": 1,
        "official_website_amount": 107.8,
        "product_id": "00301-2****7-0--0_merge"
      },
      {
        "id": "2",
        "installment_official_website_amount": null,
        "installment_period_type": null,
        "measure_id": 1,
        "official_website_amount": 0,
        "product_id": "00301-2****2-0--0_merge"
      },
      {
        "id": "3",
        "installment_official_website_amount": null,
        "installment_period_type": null,
        "measure_id": 1,
        "official_website_amount": 28,
        "product_id": "00301-4****4-0--0"
      },
      {
        "id": "4",
        "installment_official_website_amount": null,
        "installment_period_type": null,
        "measure_id": 1,
        "official_website_amount": 2915,
        "product_id": "00301-2****5-0--0_merge"
      },
      {
        "id": "5",
        "installment_official_website_amount": "1003.33",
        "installment_period_type": 2,
        "measure_id": 1,
        "official_website_amount": 8.33,
        "product_id": "OFFI67********74347776"
      }
    ]
  },
  "optional_discount_rating_results": [
    {
      "amount": 2604.46,
      "best_offer": 1,
      "discount_amount": 454.67,
      "discount_id": "b6ffa4********9ea85021f67a59dd9b",
      "discount_name": "伙伴授予折扣",
      "discount_type": 607,
      "installment_amount": "852.83",
      "installment_official_discount_amount": "150.50",
      "installment_official_website_amount": "1003.33",
      "installment_period_type": 2,
      "measure_id": 1,
      "official_website_amount": 3059.13,
      "product_rating_results": [
        {
          "amount": 91.63,
          "discount_amount": 16.17,
          "id": "1",
          "installment_amount": null,
          "installment_official_discount_amount": null,
          "installment_official_website_amount": null,
          "installment_period_type": null,
          "measure_id": 1,
          "official_website_amount": 107.8,
          "product_id": "00301-2****7-0--0_merge"
        },
        {
          "amount": 0,
          "discount_amount": 0,
          "id": "2",
          "installment_amount": null,
          "installment_official_discount_amount": null,
          "installment_official_website_amount": null,
          "installment_period_type": null,
          "measure_id": 1,
          "official_website_amount": 0,
          "product_id": "00301-2****2-0--0_merge"
        },
        {
          "amount": 28,
          "discount_amount": 0,
          "id": "3",
          "installment_amount": null,
          "installment_official_discount_amount": null,
          "installment_official_website_amount": null,
          "installment_period_type": null,
          "measure_id": 1,
          "official_website_amount": 28,
          "product_id": "00301-4****4-0--0"
        },
        {
          "amount": 2477.75,
          "discount_amount": 437.25,
          "id": "4",
          "installment_amount": null,
          "installment_official_discount_amount": null,
          "installment_official_website_amount": null,
          "installment_period_type": null,
          "measure_id": 1,
          "official_website_amount": 2915,
          "product_id": "00301-2****5-0--0_merge"
        },
        {
          "amount": 7.08,
          "discount_amount": 1.25,
          "id": "5",
          "installment_amount": "852.83",
          "installment_official_discount_amount": "150.50",
          "installment_official_website_amount": "1003.33",
          "installment_period_type": 2,
          "measure_id": 1,
          "official_website_amount": 8.33,
          "product_id": "OFFI67********74347776"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
