# ShowEquipmentLanInfo

查询智能企业网关设备LAN口配置

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment/{{equipment_id}}/lan-interface`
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
hcloud EC ShowEquipmentLanInfo --cli-profile=profileName --domain_id=value --equipment_id=value --ieg_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  lan_interfaces.[N].interface_name
    string    接口名字
  lan_interfaces.[N].interface_type
    string    接口类型
  lan_interfaces.[N].vlan_id
    integer    VlanID
  lan_interfaces.[N].ip_address
    string    IPv4地址
  lan_interfaces.[N].dhcp
    boolean    DHCP开关
  lan_interfaces.[N].start_ip_address
    string    DHCP地址池起始IP地址
  lan_interfaces.[N].end_ip_address
    string    DHCP地址池结束IP地址
  lan_interfaces.[N].lease_time
    integer    地址租期(分钟)
  lan_interfaces.[N].post_to_cloud
    boolean    发布到企业连接网络
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lan_interfaces": [
    {
      "dhcp": true,
      "end_ip_address": "192.168.10.254",
      "interface_name": "GigabitEthernet0/0/1",
      "interface_type": "l3 main interface",
      "ip_address": "192.168.10.1/24",
      "lease_time": 0,
      "post_to_cloud": true,
      "start_ip_address": "192.168.10.1",
      "vlan_id": null
    },
    {
      "dhcp": true,
      "end_ip_address": null,
      "interface_name": "Vlanif1",
      "interface_type": "vlan interface",
      "ip_address": "192.168.8.2/24",
      "lease_time": null,
      "post_to_cloud": false,
      "start_ip_address": null,
      "vlan_id": 1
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
