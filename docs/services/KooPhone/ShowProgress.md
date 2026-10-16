# ShowProgress

实例准备进度。
调用此api的前提条件是需要先调用prepare接口。
循环调用此接口直到云机状态为正常则可开启串流。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`POST /v1/instances/prepare-progress`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    body    实例id
  --user_id
    required    string    body    用户id
```

## 请求示例

```bash
hcloud KooPhone ShowProgress --cli-profile=profileName --instance_id=value --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.status
    integer    实例准备状态。0：正常，1：排队中，2：还原中和离线，-1：处理失败，3：备份中
  data.waitingCount
    integer    等待时间
  error_code
    string    错误码
  error_msg
    string    错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "status": 0,
    "waitingCount": 0
  },
  "error_code": "0",
  "error_msg": "OK"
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
