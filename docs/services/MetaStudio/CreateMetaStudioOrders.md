# CreateMetaStudioOrders

该接口用于订购MetaStudio服务的包周期,一次性,按需套餐包产品

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/mss/public/orders`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --cloud_services.[N].is_auto_pay
    optional    integer    body    是否自动支付：下单订购后，是否自动从客户的华为云账户中支付，而不需要客户手动去进行支付； 
    1：是（会自动选择折扣和优惠券进行优惠，然后自动从客户华为云账户中支付），自动支付失败后会生成订单成功(该订单应付金额是优惠后金额)、但订单状态为“待支付”，等待客户手动支付(手动支付时，客户还可以修改系统自动选择的折扣和优惠券)。
    0：否（需要客户手动去支付，客户可以选择折扣和优惠券）。
    默认值为“0”。
  --cloud_services.[N].is_auto_renew
    optional    integer    body    是否自动续订，为空时表示不自动续订；
    1：自动续订
    0：不自动续订（默认）
  --cloud_services.[N].period_num
    optional    integer    body    订购周期数
    取值大于0；小于等于0会报错
  --cloud_services.[N].period_type
    optional    integer    body    订购周期类型：
    2：月；
    3：年；
    6：一次性;
  --cloud_services.[N].resource_spec_code
    optional    string    body    用户购买云服务产品的资源规格，详见[资源类型](metastudio_02_0042.xml)。
  --cloud_services.[N].subscription_num
    optional    integer    body    订购数量；
    取值大于0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio CreateMetaStudioOrders --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateMetaStudioOrders --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cloud_services": [
      {
        "is_auto_pay": 0,
        "is_auto_renew": 0,
        "period_num": 1,
        "period_type": 2,
        "resource_spec_code": "hws.resource.type.metastudio.avatarmodeling.number",
        "subscription_num": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio CreateMetaStudioOrders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订购的订单结果信息列表；
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MSS.00000005",
  "error_msg": "Forbidden"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
