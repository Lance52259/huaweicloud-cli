# ShowOverview

获取服务器总览

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/sources/overview`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud SMS ShowOverview --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  waiting
    integer    等待中
  replicate
    integer    复制中
  syncing
    integer    同步中
  stopped
    integer    已暂停
  deleting
    integer    删除中
  cutovering
    integer    启动目的端中
  unavailable
    integer    环境校验不通过
  stopping
    integer    暂停中
  skipping
    integer    跳过中
  finished
    integer    启动目的端完成
  initialize
    integer    初始化
  error
    integer    错误
  cloning
    integer    等待克隆完成
  unconfigured
    integer    未配置目的端
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cloning": 0,
  "cutovering": 0,
  "deleting": 1,
  "error": 3,
  "finished": 6,
  "initialize": 0,
  "replicate": 0,
  "stopped": 0,
  "stopping": 1,
  "syncing": 0,
  "unavailable": 0,
  "unconfigured": 13,
  "waiting": 0
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
