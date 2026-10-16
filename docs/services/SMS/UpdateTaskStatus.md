# UpdateTaskStatus

管理迁移任务，包括启动任务，暂停任务，同步任务，日志上传，删除快照资源等。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/tasks/{{task_id}}/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    迁移任务ID
  --operation
    required    string    body    操作任务的具体动作
    start:开始任务
    stop:停止任务
    test:测试
    cutover:启动目的端
    clone_test:克隆测试
    restart:重新开始
    network_check:网络质量检测
    skip:跳过一致性校验子任务
    clear:清理快照资源
    migration_test: 开始迁移演练
    error_for_overspeed:处理任务超速，任务自动暂停
  --is_need_consistency_check
    optional    boolean    body    是否进行一致性校验
  --switch_hce
    optional    boolean    body    是否切换hce，仅支持linux的迁移任务
  --template_id
    optional    string    body    模板id
```

## 请求示例

1. 执行 `hcloud SMS UpdateTaskStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateTaskStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_need_consistency_check": true,
    "operation": "value",
    "switch_hce": true,
    "template_id": "value"
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud SMS UpdateTaskStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    管理迁移任务成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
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
