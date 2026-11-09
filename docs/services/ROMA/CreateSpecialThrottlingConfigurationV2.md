# CreateSpecialThrottlingConfigurationV2

流控策略可以限制一段时间内可以访问API的最大次数，也可以限制一段时间内单个租户和单个APP可以访问API的最大次数。

如果想要对某个特定的APP进行特殊设置，例如设置所有APP每分钟的访问次数为500次，但想设置APP1每分钟的访问次数为800次，可以通过在流控策略中设置特殊APP来实现该功能。

为流控策略添加一个特殊设置的对象，[可以是APP，也可以是租户。](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)[对象为APP。](tag:Site)

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/instances/{{instance_id}}/throttles/{{throttle_id}}/throttle-specials`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --throttle_id
    required    string    path    流控策略的编号
  --call_limits
    required    integer    body    流控时间内特殊对象能够访问API的最大次数限制
  --object_id
    required    string    body    特殊APP的编号[或特殊租户的帐号ID](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)
  --object_type
    required    string    body    特殊对象类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA CreateSpecialThrottlingConfigurationV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateSpecialThrottlingConfigurationV2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "call_limits": 150,
    "object_id": "98efd77d10b54eca8170ed30a4a286a4",
    "object_type": "APP"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "throttle_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA CreateSpecialThrottlingConfigurationV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    特殊配置的编号
  call_limits
    integer    特殊对象在流控时间内能够访问API的最大次数限制
  apply_time
    string    设置时间
  app_name
    string    作用的APP名称
  app_id
    string    作用的APP编号
  object_id
    string    特殊对象的身份标识
  object_type
    string    特殊对象类型：APP、USER
  object_name
    string    [作用的APP或租户的名称](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)[作用的APP或租户ID](tag:Site)
  throttle_id
    string    流控策略编号
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_id": "356de8eb7a8742168586e5daf5339965",
  "app_name": "app_demo",
  "apply_time": "2020-08-04T02:40:56.717710961Z",
  "call_limits": 150,
  "id": "a3e9ff8db55544ed9db91d8b048770c0",
  "object_id": "356de8eb7a8742168586e5daf5339965",
  "object_name": "app_demo",
  "object_type": "APP",
  "throttle_id": "3437448ad06f4e0c91a224183116e965"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2003",
  "error_msg": "The parameter value is too large,parameterName:call_limits. Please refer to the support documentation"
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
  "error_code": "APIG.3004",
  "error_msg": "App 356de8eb7a8742168586e5daf5339965 does not exist"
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
