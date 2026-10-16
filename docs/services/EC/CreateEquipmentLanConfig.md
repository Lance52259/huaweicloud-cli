# CreateEquipmentLanConfig

创建智能企业网关设备LAN口配置

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment/{{equipment_id}}/lan-interface`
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
  --dhcp
    required    boolean    body    DHCP开关
  --interface_name
    required    string    body    接口名字
  --interface_type
    required    string    body    接口类型
  --ip_address
    required    string    body    IPv4地址
  --post_to_cloud
    required    boolean    body    发布到企业连接网络
  --end_ip_address
    optional    string    body    DHCP地址池结束IP地址
  --lease_time
    optional    integer    body    地址租期(分钟)
  --start_ip_address
    optional    string    body    DHCP地址池起始IP地址
  --vlan_id
    optional    integer    body    VlanID
```

## 请求示例

1. 执行 `hcloud EC CreateEquipmentLanConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC CreateEquipmentLanConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dhcp": true,
    "end_ip_address": "value",
    "interface_name": "value",
    "interface_type": "value",
    "ip_address": "value",
    "lease_time": 1,
    "post_to_cloud": true,
    "start_ip_address": "value",
    "vlan_id": 1
  },
  "path": {
    "domain_id": "value",
    "equipment_id": "value",
    "ieg_id": "value"
  }
}
```

```bash
hcloud EC CreateEquipmentLanConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  dhcp
    boolean    DHCP开关
  end_ip_address
    string    DHCP地址池结束IP地址
  interface_name
    string    接口名字
  interface_type
    string    接口类型
  ip_address
    string    IPv4地址
  lease_time
    integer    地址租期(分钟)
  post_to_cloud
    boolean    发布到企业连接网络
  start_ip_address
    string    DHCP地址池起始IP地址
  vlan_id
    integer    VlanID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "dhcp": true,
  "end_ip_address": "172.168.1.254",
  "interface_name": "GigabitEthernet0/0/1",
  "interface_type": "l3 sub interface",
  "ip_address": "172.168.1.1/24",
  "lease_time": 10,
  "post_to_cloud": true,
  "start_ip_address": "172.168.1.1",
  "vlan_id": 100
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
