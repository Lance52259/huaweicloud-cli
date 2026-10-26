# ListIncentiveDiscountPolicies

伙伴在伙伴销售平台上查询产品的折扣和激励策略。

伙伴登录合作伙伴中心查看产品的折扣和激励策略请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/dp_120400.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/products/incentive-discount-policies`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --time
    required    string    query    查询策略的指定时间。东八区时间，格式：YYYY-MM。 说明： 实际查询结果为指定时间所在月最后一天23:59:59的策略情况。
  --limit
    optional    integer    query    每次查询的数量，默认值为10。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --service_type_code
    optional    string    query    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串时，作为筛选条件。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ListIncentiveDiscountPolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListIncentiveDiscountPolicies --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "service_type_code": "value",
    "time": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ListIncentiveDiscountPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policies.[N].service_type_code
    string    云服务类型列表。
  policies.[N].service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  policies.[N].incentive_policy
    string    激励策略。 0：非特定产品1：特定产品2：无业绩无返点13：有业绩无返点
  policies.[N].allow_discount
    string    是否允许应用伙伴授予折扣。 YES：允许应用NO：不许应用
  total_count
    integer    查询总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policies": [
    {
      "allow_discount": null,
      "incentive_policy": "0",
      "service_type_code": "hws.service.type.workplace",
      "service_type_name": "华为云WeLink"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
