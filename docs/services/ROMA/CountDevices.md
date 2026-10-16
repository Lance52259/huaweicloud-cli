# CountDevices

设备数量统计

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/statistics/devices-count`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud ROMA CountDevices --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  product_templates.product_templates_numbers
    integer    产品模板数量
  products.normal_products_numbers
    integer    普通产品数量
  products.gateway_products_numbers
    integer    网关产品数量
  devices.normal_devices.never_connected
    integer    从未连接过的设备数量
  devices.normal_devices.online
    integer    在线设备数量
  devices.normal_devices.offline
    integer    离线设备数量
  devices.gateway_devices.never_connected
    integer    从未连接过的设备数量
  devices.gateway_devices.online
    integer    在线设备数量
  devices.gateway_devices.offline
    integer    离线设备数量
  devices.subsets_devices.never_connected
    integer    从未连接过的设备数量
  devices.subsets_devices.online
    integer    在线设备数量
  devices.subsets_devices.offline
    integer    离线设备数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
