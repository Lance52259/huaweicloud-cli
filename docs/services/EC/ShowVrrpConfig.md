# ShowVrrpConfig

查询vrrp配置列表

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/vrrp-config`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户账号ID
  --ieg_id
    required    string    path    智能企业网关ID
```

## 请求示例

```bash
hcloud EC ShowVrrpConfig --cli-profile=profileName --domain_id=value --ieg_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vrrp_configs.[N].ieg_id
    string    智能企业网关ID
  vrrp_configs.[N].virtual_router_id
    integer    虚路由ID
  vrrp_configs.[N].virtual_ip
    string    虚IP
  vrrp_configs.[N].active_equipment_id
    string    主设备ID
  vrrp_configs.[N].active_interface_name
    string    主设备接口名字
  vrrp_configs.[N].standby_equipment_id
    string    备设备ID
  vrrp_configs.[N].standby_interface_name
    string    备设备接口名字
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "vrrp_configs": [
    {
      "active_equipment_id": "c56dcc7a-3a15-4fec-9f73-e937036cee1a",
      "active_interface_name": "GigabitEthernet0/0/1",
      "ieg_id": "1eaf21ea-0c25-4634-80bc-764a49253dad",
      "standby_equipment_id": "4dcf4b8d-1fa9-4ba6-a6b1-bf50eccd809c",
      "standby_interface_name": "GigabitEthernet0/0/1",
      "virtual_ip": "192.168.10.1",
      "virtual_router_id": 1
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
