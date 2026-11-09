# AssociateRequestThrottlingPolicy

将流控策略应用于API，则所有对该API的访问将会受到该流控策略的限制。当一定时间内的访问次数超过流控策略设置的API最大访问次数限制后，后续的访问将会被拒绝，从而能够较好的保护后端API免受异常流量的冲击，保障服务的稳定运行。为指定的共享版-API绑定流控策略，绑定时，需要指定在哪个环境上生效。同一个API发布到不同的环境可以绑定不同的流控策略；一个API在发布到特定环境后只能绑定一个默认的流控策略。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`POST /v1.0/apigw/throttle-bindings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --publish_ids
    required    string    query    API的发布记录编号
  --strategy_id
    required    string    query    流控策略编号
  --publish_ids.[N]
    required    array<string>    body    API的发布记录编号
  --strategy_id
    required    string    body    流控策略编号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG AssociateRequestThrottlingPolicy/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG AssociateRequestThrottlingPolicy/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "publish_ids": [
      {}
    ],
    "strategy_id": "0325b671-2d50-4614-9868-22102262695d"
  },
  "query": {
    "publish_ids": "value",
    "strategy_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG AssociateRequestThrottlingPolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  throttle_applys.[N].publish_id
    string    API的发布记录编号
  throttle_applys.[N].scope
    integer    策略作用域，取值如下：
    - 1: 整个API
    - 2: 单个用户
    - 3: 单个APP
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
      "apply_time": "2017-12-29T03:01:11.138456Z",
      "id": "507c6a9f-8322-4dc2-8ba5-b4d74e3690d3",
      "publish_id": "374a6d5a-20c7-4ea1-82e1-19fce4556956",
      "scope": 1,
      "strategy_id": "0325b671-2d50-4614-9868-22102262695d"
    },
    {
      "apply_time": "2017-12-29T03:01:11.138456Z",
      "id": "90f05978-06a3-4096-8bea-b5e2fa12b843",
      "publish_id": "65e6fe53-1ac3-4481-ba36-9f0bc6f22057",
      "scope": 1,
      "strategy_id": "0325b671-2d50-4614-9868-22102262695d"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
