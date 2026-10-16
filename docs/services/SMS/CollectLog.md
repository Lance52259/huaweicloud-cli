# CollectLog

上传迁移任务的日志。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/tasks/{{task_id}}/log`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    迁移任务ID
  --log_bucket
    required    string    body    指定桶名称
```

## 请求示例

```bash
hcloud SMS CollectLog --cli-profile=profileName --task_id=value --log_bucket=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    上传迁移任务的日志成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
