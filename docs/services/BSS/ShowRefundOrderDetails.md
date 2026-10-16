# ShowRefundOrderDetails

功能描述：伙伴/客户在伙伴/客户销售平台查询某次退订订单或者降配订单的退款金额来自哪些资源和对应订单

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/orders/customer-orders/refund-orders`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --order_id
    required    string    query    退订订单或者降配订单的ID。
  --customer_id
    optional    string    query    客户账号ID，非必填，范围限制:0-64，伙伴查询子客户退款订单的金额详情必须携带该字段。
  --indirect_partner_id
    optional    string    query    云经销商ID，非必填，范围限制:0-64，如果华为云总经销商（一级经销商）需要查询云经销商的子客户退款订单的金额详情必须携带该字段。除此之外，此参数不做处理。|
```

## 请求示例

```bash
hcloud BSS ShowRefundOrderDetails --cli-profile=profileName --order_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    查询总数。
  refund_infos.[N].id
    string    该记录的ID。
  refund_infos.[N].amount
    number    金额。 金额为负数，表示退订金额。金额为正数，表示已消费金额或收取的退订手续费。
  refund_infos.[N].measure_id
    string    金额的度量单位。 1：元
  refund_infos.[N].customer_id
    string    客户账号ID。
  refund_infos.[N].resource_type_code
    string    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用查询资源类型列表接口获取。
  refund_infos.[N].service_type_code
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  refund_infos.[N].resource_type_name
    string    资源类型名称。例如ECS的资源类型名称为“云主机”。
  refund_infos.[N].service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  refund_infos.[N].region_code
    string    云服务区编码，例如：“cn-north-1”。具体请参见地区和终端节点对应云服务的“区域”列的值。
  refund_infos.[N].base_order_id
    string    退订金额、已消费金额或收取退订手续费对应的原订单ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "refund_infos": [
    {
      "amount": -1200,
      "base_order_id": "CS20061811411F8CI",
      "customer_id": "cd1b7080452c410fa2b922baa9b6a408",
      "id": "e9bb1650-0f34-49b8-9628-23d4155abc1c",
      "measure_id": "1",
      "region_code": "cn-north-1",
      "resource_type_code": "hws.resource.type.volume",
      "resource_type_name": "云硬盘",
      "service_type_code": "hws.service.type.ebs",
      "service_type_name": "云硬盘"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
