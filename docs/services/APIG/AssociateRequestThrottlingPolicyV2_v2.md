# AssociateRequestThrottlingPolicyV2

将流控策略应用于API，则所有对该API的访问将会受到该流控策略的限制。


当一定时间内的访问次数超过流控策略设置的API最大访问次数限制后，后续的访问将会被拒绝，从而能够较好的保护后端API免受异常流量的冲击，保障服务的稳定运行。


为指定的API绑定流控策略，绑定时，需要指定在哪个环境上生效。同一个API发布到不同的环境可以绑定不同的流控策略；一个API在发布到特定环境后只能绑定一个默认的流控策略。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/throttle-bindings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --publish_ids.[N]
    required    array<string>    body    API的发布记录编号
  --strategy_id
    required    string    body    流控策略编号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG AssociateRequestThrottlingPolicyV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG AssociateRequestThrottlingPolicyV2/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "publish_ids": [
      {}
    ],
    "strategy_id": "0325b6712d504614986822102262695d"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG AssociateRequestThrottlingPolicyV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  throttle_applys.[N].publish_id
    string    API的发布记录编号
  throttle_applys.[N].scope
    integer    策略作用域，取值如下：
    - 1：整个API
    - 2： 单个用户
    - 3：单个APP
    
    目前只支持1
  throttle_applys.[N].strategy_id
    string    流控策略的ID
  throttle_applys.[N].apply_time
    string    绑定时间
  throttle_applys.[N].id
    string    绑定关系的ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "throttle_applys": [
    {
      "apply_time": "2020-08-03T12:25:52.257613934Z",
      "id": "3e06ac135e18477e918060d3c59d6f6a",
      "publish_id": "40e7162dc6b94bbbbb1a60d2a24b1b0c",
      "scope": 1,
      "strategy_id": "3437448ad06f4e0c91a224183116e965"
    }
  ]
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
  "error_code": "APIG.3005",
  "error_msg": "Request throttling policy 3437448ad06f4e0c91a224183116e965 does not exist"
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
