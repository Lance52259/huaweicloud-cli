# CreateAutopilotMaintenanceWindow

该API用于创建集群维护窗口。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/maintenancewindows`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --duration_hours
    required    integer    body    升级时长
  --start_time
    required    string    body    升级起始时间（UTC时间）
  --weekly_period
    required    string    body    升级周期，从"Monday,Tuesday,Wednesday,Thursday,Friday,Saturday,Sunday"中进行选择，以英文逗号分隔
    如："Friday,Saturday"
  --upgrade_scope
    optional    string    body    升级版本范围，当前只支持小版本自动升级
```

## 请求示例

1. 执行 `hcloud CCE CreateAutopilotMaintenanceWindow/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE CreateAutopilotMaintenanceWindow/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "duration_hours": 1,
    "start_time": "value",
    "upgrade_scope": "value",
    "weekly_period": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE CreateAutopilotMaintenanceWindow/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  weekly_period
    string    升级周期，从"Monday,Tuesday,Wednesday,Thursday,Friday,Saturday,Sunday"中进行选择，以英文逗号分隔
    如："Friday,Saturday"
  start_time
    string    升级起始时间（UTC时间）
  duration_hours
    integer    升级时长
  upgrade_scope
    string    升级版本范围，当前只支持小版本自动升级
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "duration_hours": 3,
  "start_time": "16:00:00",
  "upgrade_scope": "OnlyPatchVersion",
  "weekly_period": "Friday"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
