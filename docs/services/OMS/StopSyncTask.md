# StopSyncTask

当同步任务处于同步中时，调用该接口停止任务(目前只支持华北-北京四、华东-上海一和西南-贵阳一地区)。

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sync-tasks/{{sync_task_id}}/stop`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --sync_task_id
    required    string    path    同步任务ID。
```

## 请求示例

```bash
hcloud OMS StopSyncTask --cli-profile=profileName --project_id=value --sync_task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
