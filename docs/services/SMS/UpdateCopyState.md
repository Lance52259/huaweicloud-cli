# UpdateCopyState

更新任务对应源端复制状态。
在以下情况下不校验请求参数且更新不会生效：“迁移服务器”列表中“实时状态”一栏为“校验失败”、“暂停中”、“已暂停”、“删除中”、“迁移已完成”、“资源清理中”、“资源清理失败”时。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`PUT /v3/sources/{{source_id}}/changestate`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --source_id
    required    string    path    源端服务器在主机迁移服务中的ID
  --copystate
    required    string    body    源端服务器状态
    unavailable: 环境校验不通过
    waiting: 等待
    init: 初始化
    replicate: 复制
    syncing: 持续同步
    stopping: 暂停中
    stopped: 已暂停
    skipping: 跳过中
    deleting: 删除中
    clearing: 清理快照资源中
    cleared: 清理快照资源完成
    clearfailed: 清理快照资源失败
    premigready: 迁移演练就绪
    premiging: 迁移演练中
    premiged: 迁移演练完成
    premigfailed: 迁移演练失败
    cloning: 等待克隆完成
    cutovering: 启动目的端中
    finished: 启动目的端完成
    error: 错误
  --migrationcycle
    required    string    body    迁移周期
    no_ready:未就绪
    ready_for_test:已就绪
    testing:测试中
    tested:测试完成
    cutovering:启动目的端中
    cutovered:启动目的端完成
    checking:检查中
    setting:设置中
    replicating:复制中
    syncing:同步中
```

## 请求示例

```bash
hcloud SMS UpdateCopyState --cli-profile=profileName --source_id=value --copystate=value --migrationcycle=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    更新任务对应源端复制状态成功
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
