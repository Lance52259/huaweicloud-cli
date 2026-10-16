# DeleteInstance

调用此api的前提条件是租户需要先购买koophone云手机实例。
租户可以调用该openapi退订已经订购的包周期实例，不可以退订按需的实例。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`POST /v1/instances/delete`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instanceIdList.[N]
    required    array<string>    body    实例id
```

## 请求示例

1. 执行 `hcloud KooPhone DeleteInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooPhone DeleteInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instanceIdList": [
      {}
    ]
  }
}
```

```bash
hcloud KooPhone DeleteInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    返回信息
  error_code
    string    错误码，0表示成功
  error_msg
    string    错误信息， OK表示成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": null,
  "error_code": "0",
  "error_msg": "OK"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
