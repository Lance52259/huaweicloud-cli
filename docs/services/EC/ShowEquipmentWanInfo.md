# ShowEquipmentWanInfo

查询智能企业网关设备WAN口配置

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment/{{equipment_id}}/wan-interface`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户账号ID
  --equipment_id
    required    string    path    智能企业网关设备ID
  --ieg_id
    required    string    path    智能企业网关ID
```

## 请求示例

```bash
hcloud EC ShowEquipmentWanInfo --cli-profile=profileName --domain_id=value --equipment_id=value --ieg_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  wan_interfaces.[N].interface_name
    string    接口名字
  wan_interfaces.[N].ip_type
    string    IP类型
  wan_interfaces.[N].ip_address
    string    IPv4地址
  wan_interfaces.[N].gateway_ip_address
    string    网关IP
  wan_interfaces.[N].uplink_bandwidth_size
    integer    最大上行带宽
  wan_interfaces.[N].priority
    string    优先级
  wan_interfaces.[N].nat_outbound
    boolean    是否使能本地上网
  wan_interfaces.[N].tunnel_bandwidth_size
    integer    最大上云带宽
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "wan_interfaces": [
    {
      "gateway_ip_address": "10.113.210.1",
      "interface_name": "GigabitEthernet0/0/8",
      "ip_address": "10.113.210.113/24",
      "ip_type": "static",
      "nat_outbound": false,
      "priority": "Active",
      "tunnel_bandwidth_size": 10,
      "uplink_bandwidth_size": 10
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
