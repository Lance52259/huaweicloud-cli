# UpdateSpecialThrottlingConfiguration

修改某个流控策略下的某个特殊设置。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`PUT /v1.0/apigw/throttle-specials/{{strategy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --strategy_id
    required    string    path    特殊配置的编号
  --call_limits
    required    integer    body    流控时间内特殊对象能够访问API的最大次数限制
```

## 请求示例

```bash
hcloud APIG UpdateSpecialThrottlingConfiguration/v1 --cli-profile=profileName --strategy_id=value --call_limits=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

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
