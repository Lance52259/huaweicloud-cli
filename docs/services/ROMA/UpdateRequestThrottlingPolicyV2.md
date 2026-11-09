# UpdateRequestThrottlingPolicyV2

修改指定流控策略的详细信息。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apic/instances/{{instance_id}}/throttles/{{throttle_id}}`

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
  --api_call_limits
    required    integer    body    API流量限制是指时长内一个API能够被访问的次数上限。该值不超过系统默认配额限制，系统默认配额为200tps，用户可根据实际情况修改该系统默认配额。输入的值不超过2147483647。正整数。
  --name
    required    string    body    流控策略名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3 ~ 64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --time_interval
    required    integer    body    流量控制的时长单位。与“流量限制次数”配合使用，表示单位时间内的API请求次数上限。输入的值不超过2147483647。正整数。
  --time_unit
    required    string    body    流控的时间单位
  --app_call_limits
    optional    integer    body    APP流量限制是指一个API在时长之内被每个APP访问的次数上限，该数值不超过用户流量限制值。输入的值不超过2147483647。正整数。
  --enable_adaptive_control
    optional    string    body    是否开启动态流控：
    - TRUE
    - FALSE
    
    暂不支持
  --ip_call_limits
    optional    integer    body    源IP流量限制是指一个API在时长之内被每个IP访问的次数上限，该数值不超过API流量限制值。输入的值不超过2147483647。正整数。
  --remark
    optional    string    body    流控策略描述字符长度不超过255。
    > 中文字符必须为UTF-8或者unicode编码。
  --type
    optional    integer    body    流控策略的类型
    - 1：基础，表示绑定到流控策略的单个API流控时间内能够被调用多少次。
    - 2：共享，表示绑定到流控策略的所有API流控时间内能够被调用多少次。
  --user_call_limits
    optional    integer    body    [用户流量限制是指一个API在时长之内每一个用户能访问的次数上限，该数值不超过API流量限制值。输入的值不超过2147483647。正整数。](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)[site不支持用户流量限制,输入值为0](tag:Site)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA UpdateRequestThrottlingPolicyV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateRequestThrottlingPolicyV2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "api_call_limits": 800,
    "app_call_limits": 300,
    "enable_adaptive_control": false,
    "ip_call_limits": 600,
    "name": "throttleName",
    "remark": "API每秒800次，用户500次，APP300次，IP600次",
    "time_interval": 1,
    "time_unit": "SECOND",
    "type": 1,
    "user_call_limits": 500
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
hcloud ROMA UpdateRequestThrottlingPolicyV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_call_limits
    integer    APP流量限制是指一个API在时长之内被每个APP访问的次数上限，该数值不超过用户流量限制值。输入的值不超过2147483647。正整数。
  name
    string    流控策略名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3 ~ 64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  time_unit
    string    流控的时间单位
  remark
    string    流控策略描述字符长度不超过255。
    > 中文字符必须为UTF-8或者unicode编码。
  api_call_limits
    integer    API流量限制是指时长内一个API能够被访问的次数上限。该值不超过系统默认配额限制，系统默认配额为200tps，用户可根据实际情况修改该系统默认配额。输入的值不超过2147483647。正整数。
  type
    integer    流控策略的类型
    - 1：基础，表示绑定到流控策略的单个API流控时间内能够被调用多少次。
    - 2：共享，表示绑定到流控策略的所有API流控时间内能够被调用多少次。
  enable_adaptive_control
    string    是否开启动态流控：
    - TRUE
    - FALSE
    
    暂不支持
  user_call_limits
    integer    [用户流量限制是指一个API在时长之内每一个用户能访问的次数上限，该数值不超过API流量限制值。输入的值不超过2147483647。正整数。](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)[site不支持用户流量限制,输入值为0](tag:Site)
  time_interval
    integer    流量控制的时长单位。与“流量限制次数”配合使用，表示单位时间内的API请求次数上限。输入的值不超过2147483647。正整数。
  ip_call_limits
    integer    源IP流量限制是指一个API在时长之内被每个IP访问的次数上限，该数值不超过API流量限制值。输入的值不超过2147483647。正整数。
  id
    string    流控策略的ID
  bind_num
    integer    流控绑定的API数量
  is_inclu_special_throttle
    integer    是否包含特殊流控配置
    - 1：包含
    - 2：不包含
  create_time
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_call_limits": 800,
  "app_call_limits": 300,
  "bind_num": 0,
  "create_time": "2020-07-31T08:44:02.205366118Z",
  "enable_adaptive_control": "FALSE",
  "id": "3437448ad06f4e0c91a224183116e965",
  "ip_call_limits": 600,
  "is_inclu_special_throttle": 2,
  "name": "throttle_demo",
  "remark": "Throttling Policy 1",
  "time_interval": 1,
  "time_unit": "SECOND",
  "type": 1,
  "user_call_limits": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
