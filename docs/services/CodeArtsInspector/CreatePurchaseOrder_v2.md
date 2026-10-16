# CreatePurchaseOrder

订购下单接口

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{service}}/subscription/purchase`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service
    required    string    path    servicename,购买vss服务时使用"webscan"
  --charging_mode
    required    integer    body    计费模式：
    0：一次性计费（默认值，对应包年包月）
    10：RI
  --cloud_service_type
    required    string    body    用户购买的云服务的主云服务类型
  --is_auto_pay
    required    integer    body    该请求参数为预留参数，当前不支持自动支付，使用接口时该参数请使用0
    0：不自动支付
    1：自动支付
  --is_auto_renew
    required    integer    body    0：不自动续订
    1：自动续订
  --period_type
    required    integer    body    订购周期类型：
    2：月；
    3：年；
    4：包小时（仅限带宽加油包购买场景使用）
    5：绝对时间；（追加附属资源场景使用，比如主机上追加云硬盘）
    6：一次性（chargingMode=1 一次性计费场景使用）
  --product_infos.[N].cloud_service_type
    required    string    body    用户购买的云服务的主云服务类型
  --product_infos.[N].product_id
    required    string    body    产品标识，通过订购询价接口获得
  --product_infos.[N].resource_speccode
    required    string    body    用户购买云服务产品的资源规格
  --product_infos.[N].resource_type
    required    string    body    用户购买云服务产品的资源类型
  --project_id
    required    string    body    project_id
  --region_id
    required    string    body    Region标识，填region编码如"cn-north-1"，对于global服务，此处固定填写虚拟的Global regionCode(global-cbc-1)
  --period_num
    optional    integer    body    period_num
  --product_infos.[N].resouce_size_measure_id
    optional    integer    body    资源容量度量标识，购买vss服务时使用14：
    15：Mbps（购买带宽时使用）
    17：GB（购买云硬盘时使用）
    14：个/次
  --product_infos.[N].resource_size
    optional    integer    body    资源容量大小
  --promotion_info
    optional    string    body    promotion_info
```

## 请求示例

1. 执行 `hcloud CodeArtsInspector CreatePurchaseOrder/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsInspector CreatePurchaseOrder/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "charging_mode": 1,
    "cloud_service_type": "value",
    "is_auto_pay": 1,
    "is_auto_renew": 1,
    "period_num": 1,
    "period_type": 1,
    "product_infos": [
      {
        "cloud_service_type": "value",
        "product_id": "value",
        "resouce_size_measure_id": 1,
        "resource_size": 1,
        "resource_speccode": "value",
        "resource_type": "value"
      }
    ],
    "project_id": "value",
    "promotion_info": "value",
    "region_id": "value"
  },
  "path": {
    "project_id": "value",
    "service": "value"
  }
}
```

```bash
hcloud CodeArtsInspector CreatePurchaseOrder/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    order_id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "fc6d40abe7e54492b7c7aa5"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
