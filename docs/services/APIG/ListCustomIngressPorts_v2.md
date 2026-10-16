# ListCustomIngressPorts

查询实例的自定义入方向端口列表。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/custom-ingress-ports`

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
    optional    integer    query    入方向端口的端口号，支持的端口范围为1024~49151。
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --protocol
    optional    string    query    入方向端口的请求协议。
    - HTTP: 入方向端口为HTTP协议。
    - HTTPS: 入方向端口为HTTPS协议。
```

## 请求示例

1. 执行 `hcloud APIG ListCustomIngressPorts/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListCustomIngressPorts/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "ingress_port": 1,
    "limit": 1,
    "offset": 1,
    "protocol": "value"
  }
}
```

```bash
hcloud APIG ListCustomIngressPorts/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  ingress_port_infos.[N].protocol
    string    实例自定义入方向端口协议。
    - HTTP：实例自定义入方向端口使用HTTP协议。
    - HTTPS：实例自定义入方向端口使用HTTPS协议。
  ingress_port_infos.[N].ingress_port
    integer    实例自定义入方向端口，支持的端口范围为1024~49151。
  ingress_port_infos.[N].ingress_port_id
    string    实例自定义入方向端口ID。
  ingress_port_infos.[N].status
    string    实例自定义入方向端口的有效状态。
    - normal：实例自定义入方向端口状态正常。
    - abnormal：实例自定义入方向端口状态异常，无法使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ingress_port_infos": [
    {
      "ingress_port": 8080,
      "ingress_port_id": "0ae98839d78043d8a6dff54d7cb096dc",
      "protocol": "HTTP",
      "status": "normal"
    }
  ],
  "size": 1,
  "total": 1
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIC.9000",
  "error_msg": "Failed to request internal service"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
