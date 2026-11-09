# UpdateTaskStatus

管理迁移任务，包括启动任务，暂停任务，同步任务，日志上传，删除快照资源等。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/tasks/{{task_id}}/action`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SMS UpdateTaskStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateTaskStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "is_need_consistency_check": true,
    "operation": "start",
    "switch_hce": true,
    "template_id": "string"
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMS UpdateTaskStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    管理迁移任务成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{}"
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
