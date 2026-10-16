# UpdateInstanceMonitor

设置实例秒级监控，包括1秒监控和5秒监控。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/monitor-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --monitor_switch
    required    boolean    body    实例秒级监控开关。
    
    - true：开启
    - false：关闭
  --period
    optional    integer    body    采集周期，仅在monitor_switch为true时生效。默认为5s。monitor_switch为false时，不传该参数。取值：
    
    - 1：采集周期为1s。
    - 5：采集周期为5s。
```

## 请求示例

1. 执行 `hcloud GaussDB UpdateInstanceMonitor --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateInstanceMonitor --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "monitor_switch": true,
    "period": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateInstanceMonitor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    修改秒级监控的任务流ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "6b7dd5d4-4590-4f14-b164-a8737ce071d5"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
