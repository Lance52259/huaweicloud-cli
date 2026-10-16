# ShowDetailsOfARequestThrottlingPolicy

查看指定流控策略的详细信息。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/throttles/{{throttle_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --throttle_id
    required    string    path    流控策略的ID
```

## 请求示例

```bash
hcloud APIG ShowDetailsOfARequestThrottlingPolicy/v1 --cli-profile=profileName --throttle_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bind_num
    integer    流控绑定的API数量
  is_include_special_throttle
    integer    是否包含特殊流控配置：
    - 1：包含
    - 2：不包含
  create_time
    string    创建时间
  remark
    string    描述
  type
    integer    流控策略的类型，取值如下：
    - 1：独享
    - 2：共享
  time_interval
    integer    流控的时长
  ip_call_limits
    integer    单个IP流控时间内能够访问API的次数限制
  app_call_limits
    integer    单个APP流控时间内能够访问API的次数限制
  name
    string    流控策略的名称
  time_unit
    string    流控的时间单位
  api_call_limits
    integer    单个API流控时间内能够被访问的次数限制
  id
    string    流控策略的ID
  user_call_limits
    integer    单个用户流控时间内能够访问API的次数限制
  enable_adaptive_control
    string    是否开启动态流控：
    - TRUE
    - FALSE
    
    暂不支持
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_call_limits": 800,
  "app_call_limits": 300,
  "bind_num": 0,
  "create_time": "2017-12-29T01:55:59.9904225Z",
  "enable_adaptive_control": "FALSE",
  "id": "0325b671-2d50-4614-9868-22102262695d",
  "ip_call_limits": 600,
  "is_inclu_special_throttle": 2,
  "name": "每秒800次",
  "remark": "API每秒800次，用户500次，APP300次，IP600次",
  "time_interval": 1,
  "time_unit": "SECOND",
  "type": 1,
  "user_call_limits": 500
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
