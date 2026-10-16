# ExecuteTriggerUpgrade

根据配置参数触发桌面升级任务。
- 支持强制升级、版本指定、超时控制及通知功能
- 触发后立即执行，不受定时任务调度

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/upgrade-task/execute`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --is_force_execute
    required    integer    body    是否强制升级：0-否 1-是
  --is_notify
    required    integer    body    通知开启：0-未开启 1-开启
  --target_version
    required    string    body    升级目标版本
  --description
    optional    string    body    升级任务描述
  --desktop_sids.[N]
    optional    array<string>    body    桌面sids列表
  --extra_params
    optional    string    body    扩展参数（JSON格式）
```

## 请求示例

1. 执行 `hcloud Workspace ExecuteTriggerUpgrade --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExecuteTriggerUpgrade --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "desktop_sids": [
      {}
    ],
    "extra_params": "value",
    "is_force_execute": 1,
    "is_notify": 1,
    "target_version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ExecuteTriggerUpgrade --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
