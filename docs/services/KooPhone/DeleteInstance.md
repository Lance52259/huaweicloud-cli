# DeleteInstance

调用此api的前提条件是租户需要先购买koophone云手机实例。
租户可以调用该openapi退订已经订购的包周期实例，不可以退订按需的实例。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`POST /v1/instances/delete`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --instanceIdList.[N]
    required    array<string>    body    实例id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooPhone DeleteInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooPhone DeleteInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instanceIdList": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooPhone DeleteInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
