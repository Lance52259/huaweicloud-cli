# CreateSpecialThrottlingConfiguration

流控策略可以限制一段时间内可以访问API的最大次数，也可以限制一段时间内单个租户和单个APP可以访问API的最大次数。 如果想要对某个特定的APP进行特殊设置，例如设置所有APP每分钟的访问次数为500次，但想设置APP1每分钟的访问次数为800次，可以通过在流控策略中设置特殊APP来实现该功能。 为流控策略添加一个特殊设置的对象，可以是APP，也可以是租户。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`POST /v1.0/apigw/throttle-specials`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --call_limits
    required    integer    body    流控时间内特殊对象能够访问API的最大次数限制
  --object_id
    required    string    body    特殊APP的编号或特殊租户的账号ID
  --object_type
    required    string    body    对象类型：APP/USER
  --strategy_id
    required    string    body    流控策略编号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG CreateSpecialThrottlingConfiguration/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG CreateSpecialThrottlingConfiguration/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "call_limits": 150,
    "object_id": "98efd77d-10b5-4eca-8170-ed30a4a286a4",
    "object_type": "APP",
    "strategy_id": "a3106cfe-801f-4919-b0d7-d785dc5b47f9"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG CreateSpecialThrottlingConfiguration/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  call_limits
    integer    特殊对象在流控时间内能够访问API的最大次数限制
  app_name
    string    作用的APP名称
  object_name
    string    作用的APP或租户的名称
  object_id
    integer    特殊对象的身份标识
  strategy_id
    string    流控策略编号
  apply_time
    string    设置时间
  id
    string    特殊配置的编号
  app_id
    string    作用的APP编号
  object_type
    integer    特殊对象的类型
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_id": "98efd77d-10b5-4eca-8170-ed30a4a286a4",
  "app_name": "app_002",
  "apply_time": "2017-12-29T03: 11: 18.2698381Z",
  "call_limits": 150,
  "id": "778879b8-df10-495b-a087-874859fdea6d",
  "object_id": "98efd77d-10b5-4eca-8170-ed30a4a286a4",
  "object_name": "app_002",
  "object_type": "APP",
  "strategy_id": "a3106cfe-801f-4919-b0d7-d785dc5b47f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
