# UpdateVrrpConfig

更新vrrp配置

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/vrrp-config/{{virtual_router_id}}`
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
  --virtual_router_id
    required    integer    path    虚路由ID
  --active_equipment_id
    required    string    body    主设备ID
  --active_interface_name
    required    string    body    主设备接口名字
  --standby_equipment_id
    required    string    body    备设备ID
  --standby_interface_name
    required    string    body    备设备接口名字
  --virtual_ip
    required    string    body    虚IP
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EC UpdateVrrpConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC UpdateVrrpConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "active_equipment_id": "3640b547-0164-40ed-9835-5cb194483ac4",
    "active_interface_name": "ieg001",
    "standby_equipment_id": "cb4a631d-2e3f-4e33-88f6-ca3fa348c36c",
    "standby_interface_name": "ieg002",
    "virtual_ip": "192.168.1.1"
  },
  "path": {
    "domain_id": "value",
    "ieg_id": "value",
    "virtual_router_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EC UpdateVrrpConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ieg_id
    string    智能企业网关ID
  virtual_router_id
    integer    虚路由ID
  virtual_ip
    string    虚IP
  active_equipment_id
    string    主设备ID
  active_interface_name
    string    主设备接口名字
  standby_equipment_id
    string    备设备ID
  standby_interface_name
    string    备设备接口名字
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active_equipment_id": "3640b547-0164-40ed-9835-5cb194483ac4",
  "active_interface_name": "ieg001",
  "ieg_id": "3640b547-0164-40ed-9835-5cb194483ac4",
  "standby_equipment_id": "cb4a631d-2e3f-4e33-88f6-ca3fa348c36c",
  "standby_interface_name": "ieg002",
  "virtual_ip": "192.168.10.1",
  "virtual_router_id": 1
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
