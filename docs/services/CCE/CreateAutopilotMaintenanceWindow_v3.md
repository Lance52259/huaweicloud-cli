# CreateAutopilotMaintenanceWindow

该API用于创建集群维护窗口。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/maintenancewindows`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CCE CreateAutopilotMaintenanceWindow/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE CreateAutopilotMaintenanceWindow/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "duration_hours": 0,
    "start_time": "string",
    "upgrade_scope": "string",
    "weekly_period": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCE CreateAutopilotMaintenanceWindow/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
