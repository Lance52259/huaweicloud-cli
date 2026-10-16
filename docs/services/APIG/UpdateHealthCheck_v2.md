# UpdateHealthCheck

修改VPC通道健康检查。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}/health-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --vpc_channel_id
    required    string    path    VPC通道的编号
  --protocol
    required    string    body    使用以下协议，对VPC中主机执行健康检查：
    - TCP
    - HTTP
    - HTTPS
  --threshold_abnormal
    required    integer    body    异常阈值。判定VPC通道中主机异常的依据为：连续检查x失败，x为您设置的异常阈值。
  --threshold_normal
    required    integer    body    正常阈值。判定VPC通道中主机正常的依据为：连续检查x成功，x为您设置的正常阈值。
  --time_interval
    required    integer    body    间隔时间：连续两次检查的间隔时间，单位为秒。必须大于timeout字段取值。
  --enable_client_ssl
    optional    boolean    body    是否开启双向认证。如果开启，则使用实例配置中的backend_client_certificate配置项的证书
  --http_code
    optional    string    body    检查目标HTTP响应时，判断成功使用的HTTP响应码。取值范围为100到599之前的任意整数值，支持如下三种格式：
    - 多个值，如：200,201,202
    - 一系列值，如：200-299
    - 组合值，如：201,202,210-299
    protocol = http时必选
  --method
    optional    string    body    健康检查时的请求方法
  --path
    optional    string    body    健康检查时的目标路径。protocol = http或https时必选
  --port
    optional    integer    body    健康检查的目标端口，缺少或port = 0时为VPC中主机的端口号。
    
    如果此端口存在非0值，则使用此端口进行健康检查。
  --status
    optional    integer    body    健康检查状态
      - 1：可用
      - 2：不可用
  --timeout
    optional    integer    body    超时时间：检查期间，无响应的时间，单位为秒。必须小于time_interval字段取值。
```

## 请求示例

1. 执行 `hcloud APIG UpdateHealthCheck/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateHealthCheck/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enable_client_ssl": true,
    "http_code": "value",
    "method": "value",
    "path": "value",
    "port": 1,
    "protocol": "value",
    "status": 1,
    "threshold_abnormal": 1,
    "threshold_normal": 1,
    "time_interval": 1,
    "timeout": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "vpc_channel_id": "value"
  }
}
```

```bash
hcloud APIG UpdateHealthCheck/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  protocol
    string    使用以下协议，对VPC中主机执行健康检查：
    - TCP
    - HTTP
    - HTTPS
  path
    string    健康检查时的目标路径。protocol = http或https时必选
  method
    string    健康检查时的请求方法
  port
    integer    健康检查的目标端口，缺少或port = 0时为VPC中主机的端口号。
    
    如果此端口存在非0值，则使用此端口进行健康检查。
  threshold_normal
    integer    正常阈值。判定VPC通道中主机正常的依据为：连续检查x成功，x为您设置的正常阈值。
  threshold_abnormal
    integer    异常阈值。判定VPC通道中主机异常的依据为：连续检查x失败，x为您设置的异常阈值。
  time_interval
    integer    间隔时间：连续两次检查的间隔时间，单位为秒。必须大于timeout字段取值。
  http_code
    string    检查目标HTTP响应时，判断成功使用的HTTP响应码。取值范围为100到599之前的任意整数值，支持如下三种格式：
    - 多个值，如：200,201,202
    - 一系列值，如：200-299
    - 组合值，如：201,202,210-299
    protocol = http时必选
  enable_client_ssl
    boolean    是否开启双向认证。如果开启，则使用实例配置中的backend_client_certificate配置项的证书
  status
    integer    健康检查状态
      - 1：可用
      - 2：不可用
  timeout
    integer    超时时间：检查期间，无响应的时间，单位为秒。必须小于time_interval字段取值。
  vpc_channel_id
    string    VPC通道的编号
  id
    string    健康检查的编号
  create_time
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2020-07-23T07:11:57Z",
  "enable_client_ssl": false,
  "http_code": "200",
  "id": "3b3d02026c5f402d85e8645ea95b0816",
  "method": "GET",
  "path": "/vpc/demo",
  "port": 22,
  "protocol": "http",
  "status": 1,
  "threshold_abnormal": 5,
  "threshold_normal": 2,
  "time_interval": 10,
  "timeout": 5,
  "vpc_channel_id": "d38c55c926ca44c2bfb37886d93b9a0d"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2001",
  "error_msg": "The request parameters must be specified, parameter name:members"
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
  "error_code": "APIG.3023",
  "error_msg": "The VPC channel does not exist,id:56a7d7358e1b42459c9d730d65b14e59"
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
