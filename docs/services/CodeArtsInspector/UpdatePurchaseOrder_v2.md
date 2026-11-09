# UpdatePurchaseOrder

变更下单接口

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{service}}/subscription/alter`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service
    required    string    path    servicename,购买vss服务时使用"webscan"
  --change_mode
    required    integer    body    change_mode
  --cloud_service_type
    required    string    body    发起规格变更操作的云服务类型
  --is_auto_pay
    required    integer    body    该请求参数为预留参数，当前不支持自动支付，使用接口时该参数请使用0
    0：不自动支付
    1：自动支付
  --product_info.cloud_service_type
    required    string    body    用户购买的云服务的主云服务类型
  --product_info.product_id
    required    string    body    产品标识，通过订购询价接口获得
  --product_info.resource_speccode
    required    string    body    用户购买云服务产品的资源规格
  --product_info.resource_type
    required    string    body    用户购买云服务产品的资源类型
  --project_id
    required    string    body    project_id
  --resource_id
    required    string    body    资源标识ID
  --product_info.resouce_size_measure_id
    optional    integer    body    资源容量度量标识，购买vss服务时使用14：
    15：Mbps（购买带宽时使用）
    17：GB（购买云硬盘时使用）
    14：个/次
  --product_info.resource_size
    optional    integer    body    资源容量大小
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsInspector UpdatePurchaseOrder/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsInspector UpdatePurchaseOrder/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "change_mode": 0,
    "cloud_service_type": "string",
    "is_auto_pay": 1,
    "product_info": {
      "cloud_service_type": "hws.service.type.webscan",
      "product_id": "00301-197022-0--0",
      "resouce_size_measure_id": 14,
      "resource_size": 1,
      "resource_speccode": "vss.domain.enterprise",
      "resource_type": "hws.resource.type.vss.domain"
    },
    "project_id": "string",
    "resource_id": "string"
  },
  "path": {
    "project_id": "value",
    "service": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsInspector UpdatePurchaseOrder/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
