# ListRequestThrottlingPoliciesThatBoundToAnApi

查询某个API绑定的流控策略列表。每个环境上应该最多只有一个流控策略。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/throttle-bindings/binded-throttles`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --api_id
    required    string    query    API编号
  --env_id
    optional    string    query    绑定的环境编号
  --limit
    optional    integer    query    每页显示的条数，默认值：20
  --offset
    optional    integer    query    页码，默认值：1
  --throttle_id
    optional    string    query    流控策略的编号
  --throttle_name
    optional    string    query    流控策略的名称
```

## 请求示例

1. 执行 `hcloud APIG ListRequestThrottlingPoliciesThatBoundToAnApi/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListRequestThrottlingPoliciesThatBoundToAnApi/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "api_id": "value",
    "env_id": "value",
    "limit": 1,
    "offset": 1,
    "throttle_id": "value",
    "throttle_name": "value"
  }
}
```

```bash
hcloud APIG ListRequestThrottlingPoliciesThatBoundToAnApi/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    满足条件的流控策略总数
  size
    integer    本次查询返回的列表长度
  throttles.[N].id
    string    流控策略的ID
  throttles.[N].name
    string    流控策略的名称
  throttles.[N].api_call_limits
    integer    单个API流控时间内能够被访问的次数限制
  throttles.[N].user_call_limits
    integer    单个用户流控时间内能够访问API的次数限制
  throttles.[N].app_call_limits
    integer    单个APP流控时间内能够访问API的次数限制
  throttles.[N].ip_call_limits
    integer    单个源IP流控时间内能够访问API的次数限制
  throttles.[N].time_interval
    integer    流控的时长
  throttles.[N].time_unit
    string    流控的时间单位
  throttles.[N].remark
    string    描述
  throttles.[N].create_time
    string    创建时间
  throttles.[N].is_include_special_throttle
    integer    是否包含特殊流控：1、包含；2、不包含
  throttles.[N].env_name
    string    流控策略生效的环境（即在哪个环境上有效）
  throttles.[N].type
    integer    流控策略的类型
  throttles.[N].bind_id
    string    流控策略与API绑定关系编号
  throttles.[N].bind_time
    string    流控策略与API绑定时间
  throttles.[N].bind_num
    integer    流控策略绑定的API数量
  throttles.[N].enable_adaptive_control
    string    是否开启动态流控，暂不支持
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "size": 1,
  "throttles": [
    {
      "api_call_limits": 1000,
      "app_call_limits": 300,
      "bind_id": "359f5c1868f647b6ad0f0d285154a791",
      "bind_num": 1,
      "bind_time": "2019-07-08T01:27:38Z",
      "create_time": "2017-12-29T01:55:59Z",
      "enable_adaptive_control": false,
      "env_name": "RELEASE",
      "id": "0325b671-2d50-4614-9868-22102262695d",
      "ip_call_limits": 100,
      "is_inclu_special_throttle": 2,
      "name": "每秒1000次",
      "remark": "API每秒1000次，用户500次，APP300次",
      "time_interval": 1,
      "time_unit": "SECOND",
      "type": 1,
      "user_call_limits": 500
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
