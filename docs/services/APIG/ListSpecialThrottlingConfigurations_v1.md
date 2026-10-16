# ListSpecialThrottlingConfigurations

查看给流控策略设置的特殊配置。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/throttle-specials/{{strategy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --strategy_id
    required    string    path    特殊配置的编号：APP, USER
  --app_name
    optional    string    query    筛选的特殊应用名称
  --limit
    optional    integer    query    每页显示的条数，默认值：20
  --object_type
    optional    string    query    特殊流控类型
  --offset
    optional    integer    query    页码，默认值：1
```

## 请求示例

1. 执行 `hcloud APIG ListSpecialThrottlingConfigurations/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListSpecialThrottlingConfigurations/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "strategy_id": "value"
  },
  "query": {
    "app_name": "value",
    "limit": 1,
    "object_type": "value",
    "offset": 1
  }
}
```

```bash
hcloud APIG ListSpecialThrottlingConfigurations/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    符合条件的特殊设置总数
  size
    integer    本次查询返回的列表长度
  throttle_specials.[N].call_limits
    integer    特殊对象在流控时间内能够访问API的最大次数限制
  throttle_specials.[N].app_name
    string    作用的APP名称
  throttle_specials.[N].object_name
    string    作用的APP或租户的名称
  throttle_specials.[N].object_id
    integer    特殊对象的身份标识
  throttle_specials.[N].strategy_id
    string    流控策略编号
  throttle_specials.[N].apply_time
    string    设置时间
  throttle_specials.[N].id
    string    特殊配置的编号
  throttle_specials.[N].app_id
    string    作用的APP编号
  throttle_specials.[N].object_type
    integer    特殊对象的类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "size": 1,
  "throttle_specials": [
    {
      "app_id": "98efd77d-10b5-4eca-8170-ed30a4a286a4",
      "app_name": "app_002",
      "apply_time": "2017-12-29T03:11:18Z",
      "call_limits": 180,
      "id": "778879b8-df10-495b-a087-874859fdea6d",
      "object_id": "98efd77d-10b5-4eca-8170-ed30a4a286a4",
      "object_name": "app_002",
      "object_type": "APP",
      "strategy_id": "a3106cfe-801f-4919-b0d7-d785dc5b47f9"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
