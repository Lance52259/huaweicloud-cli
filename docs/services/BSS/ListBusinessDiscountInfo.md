# ListBusinessDiscountInfo

功能描述：默认查询华为云框架商务（正在生效），支持产品报价项/分类报价项分页查询，返回全量阶梯折扣及站点区域信息

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/promotions/business/discount-info`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言，非必填，忽略大小写，中文：zh_cn 英文：en_us。缺省为zh_cn
  --quoting_item_type
    required    string    body    报价项类型，必填，PRODUCT_ITEM（产品报价项）/ CATEGORY_ITEM（分类报价项）
  --charging_modes.[N]
    optional    array<string>    body    计费模式，ONDEMAND：按需、ONETIME：一次性、DAILY：包天、MONTHLY：包月、1_YEARLY：包1年、2_YEARLY：包2年、3_YEARLY：包3年、4_YEARLY：包4年、5_YEARLY：包5年、1_YEARLY_RI：包1年预留实例、3_YEARLY_RI：包3年预留实例
  --cloud_service_types.[N]
    optional    array<string>    body    云服务类型编码列表，非必填，大小写不敏感，数组范围限制:0-100，字符长度限制1-64。此参数不携带或携带值为空列表或携带值为null时，不作为筛选条件。
  --limit
    optional    integer    body    查询条数，非必填，取值范围1-1000，默认值20
  --offset
    optional    integer    body    分页偏移量，非必填，取值范围0-2147483647，默认值0
  --site_code
    optional    string    body    运营站点编码，非必填，大小写不敏感，字符长度限制1-64。此参数不携带或携带值为null时，不作为筛选条件。
```

## 请求示例

1. 执行 `hcloud BSS ListBusinessDiscountInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListBusinessDiscountInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "charging_modes": [
      {}
    ],
    "cloud_service_types": [
      {}
    ],
    "limit": 1,
    "offset": 1,
    "quoting_item_type": "value",
    "site_code": "value"
  }
}
```

```bash
hcloud BSS ListBusinessDiscountInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总条数
  commerce_id
    string    商务ID
  commerce_code
    string    商务编号
  effective_time
    string    商务生效时间，UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ
  expire_time
    string    商务失效时间，UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ
  product_quoting_items.[N].item_id
    string    报价项ID
  product_quoting_items.[N].product_id
    string    产品ID
  product_quoting_items.[N].product_spec_name
    string    产品规格名称
  product_quoting_items.[N].cloud_service_type
    string    云服务编码
  product_quoting_items.[N].cloud_service_type_name
    string    云服务名称
  product_quoting_items.[N].site_code
    string    运营站点编码
  product_quoting_items.[N].related_regions.[N].region_code
    string    云服务区编码
  product_quoting_items.[N].related_regions.[N].region_name
    string    云服务区名称
  product_quoting_items.[N].charge_event_code
    string    计费事件编码
  product_quoting_items.[N].charging_mode
    string    计费模式，ONDEMAND：按需、ONETIME：一次性、DAILY：包天、MONTHLY：包月、1_YEARLY：包1年、2_YEARLY：包2年、3_YEARLY：包3年、4_YEARLY：包4年、5_YEARLY：包5年、1_YEARLY_RI：包1年预留实例、3_YEARLY_RI：包3年预留实例
  product_quoting_items.[N].preferential_category
    integer    优惠分类：0：普通优惠，1：产品阶梯，2：分时优惠
  product_quoting_items.[N].preferential_type
    integer    优惠方式：0：产品折扣，1：固定单价
  product_quoting_items.[N].sales_price
    number    固定单价（preferential_type=1固定单价时有值）
  product_quoting_items.[N].discount_ratio
    number    折扣率（preferential_type=0产品折扣时有值）
  product_quoting_items.[N].pricing_basis
    string    计费单位
  product_quoting_items.[N].effective_time
    string    报价项生效时间，UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ
  product_quoting_items.[N].expire_time
    string    报价项失效时间，UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ
  product_quoting_items.[N].product_quoting_item_steps.[N].step_id
    string    阶梯ID
  product_quoting_items.[N].product_quoting_item_steps.[N].step_no
    string    阶梯编号
  product_quoting_items.[N].product_quoting_item_steps.[N].step_start
    number    阶梯起始值
  product_quoting_items.[N].product_quoting_item_steps.[N].start_measure_id
    integer    起始值度量单位
  product_quoting_items.[N].product_quoting_item_steps.[N].step_end
    number    阶梯结束值
  product_quoting_items.[N].product_quoting_item_steps.[N].end_measure_id
    integer    结束值度量单位（1：元/美元）
  product_quoting_items.[N].product_quoting_item_steps.[N].preferential_type
    integer    优惠方式：0：产品折扣，1：固定单价
  product_quoting_items.[N].product_quoting_item_steps.[N].sales_price
    number    固定单价（preferential_type=1固定单价时有值）
  product_quoting_items.[N].product_quoting_item_steps.[N].discount_ratio
    number    折扣率（preferential_type=0产品折扣时有值）
  product_quoting_items.[N].product_quoting_item_steps.[N].pricing_basis
    string    计费单位
  category_quoting_items.[N].item_id
    string    报价项ID
  category_quoting_items.[N].cloud_service_type
    string    云服务编码
  category_quoting_items.[N].cloud_service_type_name
    string    云服务名称
  category_quoting_items.[N].commercial_resource_type
    string    商务资源类型
  category_quoting_items.[N].resource_type_code
    string    资源类型编码
  category_quoting_items.[N].resource_type_name
    string    资源类型名称
  category_quoting_items.[N].sku_family_code
    string    SKU族编码
  category_quoting_items.[N].sku_family_name
    string    SKU族名称
  category_quoting_items.[N].site_code
    string    归属站点编码
  category_quoting_items.[N].region_code
    string    区域编码
  category_quoting_items.[N].region_name
    string    区域名称
  category_quoting_items.[N].az_code
    string    可用区AZ编码
  category_quoting_items.[N].az_name
    string    可用区AZ名称
  category_quoting_items.[N].step_no
    string    阶梯编号
  category_quoting_items.[N].charging_mode
    string    计费模式，ONDEMAND：按需、ONETIME：一次性、DAILY：包天、MONTHLY：包月、1_YEARLY：包1年、2_YEARLY：包2年、3_YEARLY：包3年、4_YEARLY：包4年、5_YEARLY：包5年、1_YEARLY_RI：包1年预留实例、3_YEARLY_RI：包3年预留实例
  category_quoting_items.[N].discount_ratio
    number    折扣率
  category_quoting_items.[N].effective_time
    string    报价项生效时间，UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ
  category_quoting_items.[N].expire_time
    string    报价项失效时间，UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ
  category_quoting_item_steps.[N].step_id
    string    阶梯ID
  category_quoting_item_steps.[N].step_no
    string    阶梯编号
  category_quoting_item_steps.[N].step_start
    number    阶梯起始值
  category_quoting_item_steps.[N].start_measure_id
    integer    起始值度量单位
  category_quoting_item_steps.[N].step_end
    number    阶梯结束值
  category_quoting_item_steps.[N].end_measure_id
    integer    结束值度量单位
  category_quoting_item_steps.[N].effective_time
    string    阶梯生效时间，UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ
  category_quoting_item_steps.[N].expire_time
    string    阶梯失效时间，UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ
  category_quoting_item_steps.[N].site_code
    string    运营站点编码
  accumulation_cycle_type
    string    阶梯累计周期类型，category_quoting_item_steps有值返回时返回
  sites.[N].site_code
    string    运营站点编码
  sites.[N].site_name
    string    运营站点名称
  sites.[N].regions.[N].region_code
    string    云服务区编码
  sites.[N].regions.[N].region_name
    string    云服务区名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
