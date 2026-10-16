# BatchShowInstance

实例状态批量查询。
调用此api的前提条件是租户需要先购买koophone云手机实例。
接口返回实例当前的状态：云机状态，0：未知，1： 已停止，2：运行中，3：下线中，4：启动中， 5：已关机。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`POST /v1/instances/batch-query-status`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_ids.[N]
    required    array<string>    body    实例列表
```

## 请求示例

1. 执行 `hcloud KooPhone BatchShowInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooPhone BatchShowInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ]
  }
}
```

```bash
hcloud KooPhone BatchShowInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    响应码，错误码规范KooPhone.API.1001，数字递增
  error_msg
    string    响应描述
  data.status_results.[N].instance_id
    string    实例id
  data.status_results.[N].status
    integer    云机状态，0：未知，1： 已停止，2：运行中，3：下线中，4：启动中， 5：已关机
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "status_results": [
      {
        "instance_id": "a44uhlf7",
        "status": 0
      }
    ]
  },
  "error_code": "0",
  "error_msg": "ok"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
