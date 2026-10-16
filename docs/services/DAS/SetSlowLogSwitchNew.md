# SetSlowLogSwitchNew

设置慢日志开关

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/slow-log/set-slow-log-switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --engine_type
    required    string    body    数据库引擎类型
  --retention_hours
    required    integer    body    保存时长
  --switch_on
    required    boolean    body    是否开启
```

## 请求示例

1. 执行 `hcloud DAS SetSlowLogSwitchNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS SetSlowLogSwitchNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "engine_type": "value",
    "retention_hours": 1,
    "switch_on": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS SetSlowLogSwitchNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    是否成功
  switch_on
    boolean    开关状态
  retention_hours
    integer    保存时长
  retry
    boolean    是否需要重试
  error_msg
    string    错误信息
  can_open
    boolean    是否可以开启
  cant_open_msg
    string    无法开启的原因
  max_time_range
    integer    最大可查看时间区间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "can_open": true,
  "cant_open_msg": "string",
  "error_msg": "string",
  "max_time_range": 0,
  "retention_hours": 0,
  "retry": true,
  "success": true,
  "switch_on": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
