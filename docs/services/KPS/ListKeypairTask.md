# ListKeypairTask

根据SSH密钥对接口返回的task_id，查询SSH密钥对当前任务的执行状态。

- 云服务：KPS（KPS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
```

## 请求示例

```bash
hcloud KPS ListKeypairTask --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  server_id
    string    租户虚拟机ID
  task_id
    string    任务下发成功返回的ID
  task_status
    string    密钥对正在处理的状态。
    - READY_RESET 准备重置
    - RUNNING_RESET 正在重置
    - FAILED_RESET 重置失败
    - SUCCESS_RESET 重置成功
    - READY_REPLACE 准备替换
    - RUNNING_REPLACE 正在替换
    - FAILED_RESET 替换失败
    - SUCCESS_RESET 替换成功
    - READY_UNBIND 准备解绑
    - RUNNING_UNBIND 正在解绑
    - FAILED_UNBIND 解绑失败
    - SUCCESS_UNBIND 解绑成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "server_id": "c9aa197b-a6b6-4c33-b3a6-fa0b4ec50006",
  "task_id": "aee8d2fe-5484-4753-9177-5a38dc15546c",
  "task_status": "RUNNING_RESET"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "KPS.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
