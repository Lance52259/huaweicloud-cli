# ListTheRequestThrottlingPolicy

查询所有流控策略的信息。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/throttles`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    optional    string    query    流控策略编号
  --limit
    optional    integer    query    每页显示的条数，默认值：20
  --name
    optional    string    query    流控策略名称
  --offset
    optional    integer    query    页码，默认值：1
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，目前仅支持name
```

## 请求示例

1. 执行 `hcloud APIG ListTheRequestThrottlingPolicy/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListTheRequestThrottlingPolicy/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value"
  }
}
```

```bash
hcloud APIG ListTheRequestThrottlingPolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    符合条件的流控策略的数量
  size
    integer    本次查询返回的列表长度
  throttles.[N].bind_num
    integer    流控绑定的API数量
  throttles.[N].is_include_special_throttle
    integer    是否包含特殊流控配置：
    - 1：包含
    - 2：不包含
  throttles.[N].create_time
    string    创建时间
  throttles.[N].remark
    string    描述
  throttles.[N].type
    integer    流控策略的类型，取值如下：
    - 1：独享
    - 2：共享
  throttles.[N].time_interval
    integer    流控的时长
  throttles.[N].ip_call_limits
    integer    单个IP流控时间内能够访问API的次数限制
  throttles.[N].app_call_limits
    integer    单个APP流控时间内能够访问API的次数限制
  throttles.[N].name
    string    流控策略的名称
  throttles.[N].time_unit
    string    流控的时间单位
  throttles.[N].api_call_limits
    integer    单个API流控时间内能够被访问的次数限制
  throttles.[N].id
    string    流控策略的ID
  throttles.[N].user_call_limits
    integer    单个用户流控时间内能够访问API的次数限制
  throttles.[N].enable_adaptive_control
    string    是否开启动态流控：
    - TRUE
    - FALSE
    
    暂不支持
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "size": 1,
  "throttles": [
    {
      "api_call_limits": 500,
      "app_call_limits": 100,
      "bind_num": 1,
      "create_time": "2017-12-29T02:04:08Z",
      "enable_adaptive_control": "FALSE",
      "id": "a3106cfe-801f-4919-b0d7-d785dc5b47f9",
      "ip_call_limits": 100,
      "is_inclu_special_throttle": 2,
      "name": "每秒500次",
      "remark": "API每秒500次，用户200次，APP100次，IP100次",
      "time_interval": 1,
      "time_unit": "SECOND",
      "type": 1,
      "user_call_limits": 200
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
