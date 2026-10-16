# CreateInstance

租户可以通过调用该接口生成实例。
该接口需要结合BatchShowSku接口一起使用，在BatchShowSku接口中获取全量的可售的sku。租户根据自己需要去选择相应规格进行订购。
调用该接口时如果想要直接购买成功，请您先在账户上充值并在订购参数中选择isAutoPay为自动付费。
如果没有选择自动付费，在调完接口后请拿对应的订单号去您账号的待支付订单中选择手动付费。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`POST /v1/instances/create`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --bandSize
    required    number    body    带宽大小,单位M
  --bandSkuId
    required    string    body    带宽商品规格id，在CBC定义
  --chargeParam.chargingMode
    required    integer    body    计费模式，1 包年包月, 当前只支持包年包月模式
  --chargeParam.periodNum
    required    integer    body    订购周期数。 当订购周期为月时，取值范围[1, 9]。 当订购周期为年时，取值范围[1,3]
  --chargeParam.periodType
    required    integer    body    订购周期类型，2：月；3：年
  --count
    required    integer    body    购买实例数量，最大2000
  --instanceNamePrefix
    required    string    body    云机实例名称前缀
  --instanceSkuId
    required    string    body    创建的实例商品规格id，在CBC定义，Console提供规格与资源池映射
  --os
    required    string    body    创建实例的镜像规格，当前支持的云手机场景下必填
  --regionId
    required    string    body    区域id
  --chargeParam.isAutoPay
    optional    integer    body    是否自动付款。默认不自动付款。 1：自动付款 0：不自动付款
  --chargeParam.isAutoRenew
    optional    integer    body    是否自动续订。 0:非自动续订 1：自动续订
  --network
    optional    string    body    网络线路类型。非必填参数，枚举值：EIP和ADN。默认是EIP类型，ADN网络要填。
  --nodeGroupId
    optional    string    body    节点组id（节点组订购必填）
```

## 请求示例

1. 执行 `hcloud KooPhone CreateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooPhone CreateInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandSize": 1,
    "bandSkuId": "value",
    "chargeParam": {
      "chargingMode": 1,
      "isAutoPay": 1,
      "isAutoRenew": 1,
      "periodNum": 1,
      "periodType": 1
    },
    "count": 1,
    "instanceNamePrefix": "value",
    "instanceSkuId": "value",
    "network": "value",
    "nodeGroupId": "value",
    "os": "value",
    "regionId": "value"
  }
}
```

```bash
hcloud KooPhone CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.orderId
    string    订单id
  data.instanceInfos.[N].instanceId
    string    实例id
  data.instanceInfos.[N].instanceName
    string    实例名称
  error_code
    string    0表示成功
  error_msg
    string    ok表示成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "instanceInfos": [
      {
        "instanceId": "11J6QVu5",
        "instanceName": "koophone-00001"
      }
    ],
    "orderId": "CS2412261442DBN4E"
  },
  "error_code": "0",
  "error_msg": "OK"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
