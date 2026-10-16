# CheckBackendConnectivity

后端连通性检测接口

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/instances/{{instance_id}}/backend/connectivity/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --backend_type
    required    string    body    后端服务配置方式 backend_address - 配置后端服务地址（不使用负载通道）  vpc_channel - 使用负载通道
  --backend_address
    optional    string    body    后端服务地址，当type为backend_address时必填
  --vpc_channel_id
    optional    string    body    负载通道编号，当type为vpc_channel时必填
```

## 请求示例

1. 执行 `hcloud ROMA CheckBackendConnectivity --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CheckBackendConnectivity --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "backend_address": "value",
    "backend_type": "value",
    "vpc_channel_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA CheckBackendConnectivity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  check_result
    string    后端服务连通性检测结果  SUCCESS - 连通  FAILED - 不连通
  failures.[N]
    array<string>    后端服务连通检测失败的列表
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "check_result": "FAILED",
  "failures": [
    "10.***.***.250:30003",
    "10.***.***.251:30003"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:eddc4d25480b4cd6b512f270a1b8b341"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
