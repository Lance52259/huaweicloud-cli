# ShowOrderParamsDetail

Query the order details.
The sample of curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXX" -H 'Content-Type:application/json;charset=utf8' -X GET  https:/accessip:port/rest/order/v3.2/parameters/{order_id}/params
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/order/v3.2/parameters/{{order_id}}/params`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --order_id
    required    string    path    Indicates the order ID. The ID can contain a maximum of 36 characters.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowOrderParamsDetail --cli-profile=profileName --order_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

No built-in error code data for this service.
