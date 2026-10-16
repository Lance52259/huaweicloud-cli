# UpdateRequestThrottlingPolicy

修改指定流控策略的详细信息。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`PUT /v1.0/apigw/throttles/{{throttle_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --throttle_id
    required    string    path    流控策略的编号
  --api_call_limits
    required    integer    body    API流量限制是指时长内一个API能够被访问的次数上限。该值不超过系统默认配额限制，系统默认配额为200tps，用户可根据实际情况修改该系统默认配额。输入的值不超过2147483647。正整数。
  --name
    required    string    body    流控策略名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3 ~ 64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --time_interval
    required    integer    body    流量控制的时长单位。与“流量限制次数”配合使用，表示单位时间内的API请求次数上限。输入的值不超过2147483647。正整数。
  --time_unit
    required    string    body    流控的时间单位：
    - SECOND
    - MINUTE
    - HOUR
    - DAY
  --app_call_limits
    optional    integer    body    APP流量限制是指一个API在时长之内被每个APP访问的次数上限，该数值不超过用户流量限制值。输入的值不超过2147483647。正整数。
  --enable_adaptive_control
    optional    string    body    是否开启动态流控：：
    - TRUE
    - FALSE
    
    暂不支持
  --ip_call_limits
    optional    integer    body    源IP流量限制是指一个API在时长之内被每个IP访问的次数上限，该数值不超过API流量限制值。输入的值不超过2147483647。正整数。
  --remark
    optional    string    body    流控策略描述字符长度不超过255。
    > 中文字符必须为UTF-8或者unicode编码。
  --type
    optional    integer    body    流控策略的类型，取值如下：
    - 1：独享，表示绑定到流控策略的单个API流控时间内能够被调用多少次。
    - 2：共享，表示绑定到流控策略的所有API流控时间内能够被调用多少次。
  --user_call_limits
    optional    integer    body    用户流量限制是指一个API在时长之内每一个用户能访问的次数上限，该数值不超过API流量限制值。输入的值不超过2147483647。正整数。
```

## 请求示例

1. 执行 `hcloud APIG UpdateRequestThrottlingPolicy/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateRequestThrottlingPolicy/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_call_limits": 1,
    "app_call_limits": 1,
    "enable_adaptive_control": "value",
    "ip_call_limits": 1,
    "name": "value",
    "remark": "value",
    "time_interval": 1,
    "time_unit": "value",
    "type": 1,
    "user_call_limits": 1
  },
  "path": {
    "throttle_id": "value"
  }
}
```

```bash
hcloud APIG UpdateRequestThrottlingPolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
