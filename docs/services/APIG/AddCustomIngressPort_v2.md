# AddCustomIngressPort

新增实例的自定义入方向端口，在同个实例中，一个端口仅能支持一种协议。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/custom-ingress-ports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --ingress_port
    required    integer    body    实例自定义入方向端口，支持的端口范围为1024~49151。
  --protocol
    required    string    body    实例自定义入方向端口协议。
    - HTTP：实例自定义入方向端口使用HTTP协议。
    - HTTPS：实例自定义入方向端口使用HTTPS协议。
```

## 请求示例

```bash
hcloud APIG AddCustomIngressPort/v2 --cli-profile=profileName --project_id=value --instance_id=value --ingress_port=1 --protocol=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  protocol
    string    实例自定义入方向端口协议。
    - HTTP：实例自定义入方向端口使用HTTP协议。
    - HTTPS：实例自定义入方向端口使用HTTPS协议。
  ingress_port
    integer    实例自定义入方向端口，支持的端口范围为1024~49151。
  ingress_port_id
    string    实例自定义入方向端口ID。
  status
    string    实例自定义入方向端口的有效状态。
    - normal：实例自定义入方向端口状态正常。
    - abnormal：实例自定义入方向端口状态异常，无法使用。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "ingress_port": 8080,
  "ingress_port_id": "0ae98839d78043d8a6dff54d7cb096dc",
  "protocol": "HTTP",
  "status": "normal"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIC.7211",
  "error_msg": "Parameter value does not match the rules, parameter name[protocol]"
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
