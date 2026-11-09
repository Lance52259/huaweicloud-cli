# ListResourceSpecsPrice

客户或伙伴在自建平台查询云服务类型资源规格定价，辅助购买决策

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v2/products/resource-specs-price/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言，非必填，忽略大小写，默认zh_cn，枚举：zh_cn：中文 en_us：英文
  --region_code
    required    string    body    区域编码，必填，范围1-64。
  --cloud_service_type
    optional    string    body    云服务类型编码，非必填，范围1-64，此参数不携带或携带值为null时，不作为筛选条件。
  --filters.[N].key
    optional    string    body    过滤条件的key值，必填，支持RESOURCE_SPEC：资源规格编码、CHARGING_MODE：计费模式
  --filters.[N].value
    optional    string    body    过滤条件的value值，必填，不支持模糊查询。当key=CHARGING_MODE时，此处取值如下：PERIOD：包年/包月、ON_DEMAND：按需、ONE_TIME：一次性、ON_DEMAND_PKG：按需套餐包
  --limit
    optional    integer    body    查询条数，非必填，取值范围1-50，默认值50
  --marker
    optional    string    body    翻页信息，非必填，首页查询不携带此参数或携带值为null，非首页查询传入上一页响应返回的next_marker
  --need_attributes
    optional    boolean    body    是否返回资源规格属性信息，非必填，false：不返回（默认）true：返回
  --need_price
    optional    boolean    body    是否返回资源规格官网定价信息，非必填，false：不返回（默认）true：返回
  --resource_type
    optional    string    body    资源类型编码，非必填，范围1-64，此参数不携带或携带值为null时，不作为筛选条件。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSSINTL ListResourceSpecsPrice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL ListResourceSpecsPrice --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cloud_service_type": "hws.service.type.ec2",
    "filters": [
      {
        "key": "RESOURCE_SPEC",
        "value": "ac3.2xlarge.4.linux"
      }
    ],
    "limit": 50,
    "marker": "***",
    "need_attributes": true,
    "need_price": true,
    "region_code": "ap-southeast-1",
    "resource_type": "hws.resource.type.vm"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSSINTL ListResourceSpecsPrice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info.next_marker
    string    下一页起始标识，为null代表无下一页
  region_code
    string    云服务区编码
  resource_spec_infos.[N].cloud_service_type
    string    云服务类型编码
  resource_spec_infos.[N].cloud_service_type_name
    string    云服务类型名称
  resource_spec_infos.[N].resource_type
    string    资源类型编码
  resource_spec_infos.[N].resource_type_name
    string    资源类型名称
  resource_spec_infos.[N].resource_spec
    string    云服务类型的资源规格编码
  resource_spec_infos.[N].resource_spec_name
    string    云服务类型的资源规格名称
  resource_spec_infos.[N].attributes.[N].code
    string    属性编码
  resource_spec_infos.[N].attributes.[N].name
    string    属性名称
  resource_spec_infos.[N].attributes.[N].value
    string    属性取值
  resource_spec_infos.[N].attributes.[N].unit
    string    属性单位
  resource_spec_infos.[N].attributes.[N].linear_range.min
    integer    线性属性的最小值
  resource_spec_infos.[N].attributes.[N].linear_range.max
    integer    线性属性的最大值
  resource_spec_infos.[N].attributes.[N].linear_range.step
    integer    线性属性的步长
  resource_spec_infos.[N].price_lists.[N].offering_id
    string    商品Id
  resource_spec_infos.[N].price_lists.[N].currency
    string    币种，USD
  resource_spec_infos.[N].price_lists.[N].official_price
    string    官网价
  resource_spec_infos.[N].price_lists.[N].charging_mode
    string    计费模式，PERIOD：包年/包月、ON_DEMAND：按需、ONE_TIME：一次性、ON_DEMAND_PKG：按需套餐包
  resource_spec_infos.[N].price_lists.[N].period_type
    integer    销售周期类型，0：天 2：月 3：年 4：小时
  resource_spec_infos.[N].price_lists.[N].period_nums.[N]
    array<integer>    销售周期数列表
  resource_spec_infos.[N].price_lists.[N].billing_usage_factor
    string    计费因子编码
  resource_spec_infos.[N].price_lists.[N].policy_mode
    string    定价策略模式，SIMPLE：简单定价、DIVISION：阶梯定价、CONDITION：条件选择定价
  resource_spec_infos.[N].price_lists.[N].division_pattern.pattern_type
    integer    阶梯类型，1：一次分档模式、2：累计分档模式
  resource_spec_infos.[N].price_lists.[N].division_pattern.division_type
    integer    分档类型，1：STEP，按档拆分定价、2：TIER，按最终档定价
  resource_spec_infos.[N].price_lists.[N].division_pattern.division_list.[N].begin_value
    number    阶梯起始值
  resource_spec_infos.[N].price_lists.[N].division_pattern.division_list.[N].end_value
    number    阶梯结束值
  resource_spec_infos.[N].price_lists.[N].division_pattern.division_list.[N].begin_unit
    integer    阶梯起始单位
  resource_spec_infos.[N].price_lists.[N].division_pattern.division_list.[N].end_unit
    integer    阶梯结束单位
  resource_spec_infos.[N].price_lists.[N].division_pattern.division_list.[N].official_price
    string    阶梯官网价
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].condition_type
    string    条件类型，SERVICE_HOUR_TIME：时间段 PERIOD_NUM：周期数 PERIOD_TYPE：周期类型，年、月、天、小时 PURCHASE_SCENE：订购场景，订购、续订、变更 NUMBER_OF_PEOPLE：线性大小
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].condition_statement
    string    条件表达式
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].policy_mode
    string    定价策略类型，SIMPLE：简单定价 DIVISION：阶梯定价
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].official_price
    string    阶梯官网价，policy_mode取值为SIMPLE时为官网价，如果取值为DIVISION，则价格在division_pattern中。
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].division_pattern.pattern_type
    integer    阶梯类型，1：一次分档模式、2：累计分档模式
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].division_pattern.division_type
    integer    分档类型，1：STEP，按档拆分定价、2：TIER，按最终档定价
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].division_pattern.division_list.[N].begin_value
    number    阶梯起始值
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].division_pattern.division_list.[N].end_value
    number    阶梯结束值
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].division_pattern.division_list.[N].begin_unit
    integer    阶梯起始单位
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].division_pattern.division_list.[N].end_unit
    integer    阶梯结束单位
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].division_pattern.division_list.[N].official_price
    string    阶梯官网价
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "next_marker": "ac3.2xlarge.2.linux"
  },
  "region_code": "ap-southeast-1",
  "resource_spec_infos": [
    {
      "attributes": [
        {
          "code": "entry",
          "linear_range": {
            "max": 2,
            "min": 1,
            "step": 1
          },
          "name": "memory",
          "unit": "GB",
          "value": "8"
        }
      ],
      "cloud_service_type": "hws.service.type.ec2",
      "cloud_service_type_name": "Elastic Cloud Server",
      "price_lists": [
        {
          "billing_usage_factor": "TRAFFIC***GB",
          "charging_mode": "PERIOD",
          "condition_nodes": [],
          "currency": "USD",
          "division_pattern": {
            "division_list": [
              {
                "begin_unit": 4,
                "begin_value": 0,
                "end_unit": 4,
                "end_value": -1,
                "official_price": "1.72"
              }
            ],
            "division_type": 1,
            "pattern_type": 2
          },
          "offering_id": "OFF***003",
          "official_price": "300.00",
          "period_nums": [
            1,
            2,
            3
          ],
          "period_type": 3,
          "policy_mode": "DIVISION"
        }
      ],
      "resource_spec": "ac3.2xlarge.2.linux",
      "resource_spec_name": "ARM Enhaced General Computing|ac3.2xlarge.2|8vCPUs|14.5GB|linux",
      "resource_type": "hws.resource.type.vm",
      "resource_type_name": "Cloud Host"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
