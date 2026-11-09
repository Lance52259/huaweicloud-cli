# ShowEquipmentSpecificConfig

查询智能企业网关设备基础规格配置

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/equipment-specification/{{equipment_id}}`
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
```

## 请求示例

```bash
hcloud EC ShowEquipmentSpecificConfig --cli-profile=profileName --domain_id=value --equipment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  type
    string    设备类型
  wan_interfaces.[N]
    array<string>    WAN口列表
  lte_interfaces.[N]
    array<string>    LTE口列表
  lan_interfaces.[N]
    array<string>    LAN口列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lan_interfaces": [
    "GigabitEthernet0/0/1",
    "GigabitEthernet0/0/2",
    "GigabitEthernet0/0/3",
    "GigabitEthernet0/0/4",
    "GigabitEthernet0/0/5",
    "GigabitEthernet0/0/6",
    "GigabitEthernet0/0/7"
  ],
  "lte_interfaces": [
    "Cellular0/0/0"
  ],
  "type": "standard",
  "wan_interfaces": [
    "GigabitEthernet0/0/8",
    "GigabitEthernet0/0/9"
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
