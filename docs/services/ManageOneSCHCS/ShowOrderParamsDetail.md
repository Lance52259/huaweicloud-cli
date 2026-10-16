# ShowOrderParamsDetail

查询订单详情。
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXX" -H 'Content-Type:application/json;charset=utf8' -X GET  https:/accessip:port/rest/order/v3.2/parameters/{order_id}/params
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/order/v3.2/parameters/{{order_id}}/params`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --order_id
    required    string    path    订单id,最大长度36。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowOrderParamsDetail --cli-profile=profileName --order_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "params": {
    "display": {
      "en_US": [
        {
          "label": "VPC Name",
          "type": "string",
          "value": "vpc-97ad"
        },
        {
          "label": "External Network",
          "type": "string",
          "value": "dummy_external_network"
        }
      ],
      "zh_CN": [
        {
          "label": "Region",
          "type": "string",
          "value": "NorthChina(orderp1)"
        },
        {
          "label": "VPC Name",
          "type": "string",
          "value": "vpc-97ad"
        },
        {
          "label": "External Network",
          "type": "string",
          "value": "dummy_external_network"
        }
      ]
    },
    "regionId": "cn-global-171",
    "subnet": {
      "availableZoneId": "",
      "cidr": "accessip/24",
      "dhcpEnable": true,
      "dnsList": [
        "accessip",
        "accessip"
      ],
      "gatewayIp": "accessip",
      "name": "subnet-97ae",
      "regionId": "region_id",
      "tenantId": "d559a3fc329443efbee79b555d9b332a"
    },
    "tenant_id": "d559a3fc329443efbee79b555d9b332a",
    "vpc": {
      "external_gateway_info": {
        "network_id": "e5f71c03-171c-438f-9b75-a76dd9c51a83"
      },
      "name": "vpc-97ad"
    }
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
