# AddEipV2

实例更新或绑定EIP（仅当实例为LVS类型时支持）。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/eip`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --eip_id
    optional    string    body    弹性公网IP编号
```

## 请求示例

```bash
hcloud APIG AddEipV2/v2 --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  eip_id
    string    弹性公网IP编号
  eip_address
    string    弹性公网IP
  eip_status
    string    弹性公网IP状态。
    - FREEZED：冻结
    - BIND_ERROR：绑定失败
    - BINDING：绑定中
    - PENDING_DELETE：释放中
    - PENDING_CREATE：创建中
    - NOTIFYING：创建中
    - NOTIFY_DELETE：释放中
    - PENDING_UPDATE：更新中
    - DOWN：未绑定
    - ACTIVE：绑定
    - ELB：绑定ELB
    - VPN：绑定VPN
    - ERROR：失败
  eip_ipv6_address
    string    弹性公网IP(IPV6)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "eip_address": "xxx.xxx.xxx.xxx",
  "eip_id": "85392b45-685c-4f77-b19a-14ad875b8190",
  "eip_status": "ACTIVE"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIC.7211",
  "error_msg": "Parameter value does not match the rules, parameter name[eip_id]"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIC.7302",
  "error_msg": "Instance not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIC.9000",
  "error_msg": "Failed to request internal service"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
