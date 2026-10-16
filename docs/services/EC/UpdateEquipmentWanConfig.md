# UpdateEquipmentWanConfig

更新智能企业网关设备WAN口配置

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment/{{equipment_id}}/wan-interface`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户账号ID
  --equipment_id
    required    string    path    智能企业网关设备ID
  --ieg_id
    required    string    path    智能企业网关ID
  --wan_interfaces.[N].gateway_ip_address
    optional    string    body    网关IP
  --wan_interfaces.[N].interface_name
    optional    string    body    接口名字
  --wan_interfaces.[N].ip_address
    optional    string    body    IPv4地址
  --wan_interfaces.[N].ip_type
    optional    string    body    IP类型
  --wan_interfaces.[N].nat_outbound
    optional    boolean    body    是否使能本地上网
  --wan_interfaces.[N].priority
    optional    string    body    优先级
  --wan_interfaces.[N].tunnel_bandwidth_size
    optional    integer    body    最大上云带宽
  --wan_interfaces.[N].uplink_bandwidth_size
    optional    integer    body    最大上行带宽
```

## 请求示例

1. 执行 `hcloud EC UpdateEquipmentWanConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC UpdateEquipmentWanConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "wan_interfaces": [
      {
        "gateway_ip_address": "value",
        "interface_name": "value",
        "ip_address": "value",
        "ip_type": "value",
        "nat_outbound": true,
        "priority": "value",
        "tunnel_bandwidth_size": 1,
        "uplink_bandwidth_size": 1
      }
    ]
  },
  "path": {
    "domain_id": "value",
    "equipment_id": "value",
    "ieg_id": "value"
  }
}
```

```bash
hcloud EC UpdateEquipmentWanConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  wan_interfaces
    array    设备WAN口配置列表
  wan_interfaces.gateway_ip_address
    string    网关IP
  wan_interfaces.interface_name
    string    接口名字
  wan_interfaces.ip_address
    string    IPv4地址
  wan_interfaces.ip_type
    string    IP类型
  wan_interfaces.nat_outbound
    boolean    是否使能本地上网
  wan_interfaces.priority
    string    优先级
  wan_interfaces.tunnel_bandwidth_size
    integer    最大上云带宽
  wan_interfaces.uplink_bandwidth_size
    integer    最大上行带宽
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "wan_interfaces": [
    {
      "gateway_ip_address": "192.168.1.1",
      "interface_name": "GigabitEthernet0/0/8",
      "ip_address": "192.168.1.1/24",
      "ip_type": "static",
      "nat_outbound": false,
      "priority": "Active",
      "tunnel_bandwidth_size": 15,
      "uplink_bandwidth_size": 20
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
