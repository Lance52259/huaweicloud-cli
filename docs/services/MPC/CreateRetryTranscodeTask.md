# CreateRetryTranscodeTask

重试转码任务(仅供内部调用)。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/transcodings/task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --create_time
    optional    string    body    需重试任务起始时间，yyyymmddHHMMss。
  --end_time
    optional    string    body    需重试转码结束时间，yyyymmddHHMMss。
  --task_id
    optional    string    body    重试任务Id。
  --task_type
    optional    string    body    重试任务类型。
  --tenant_id
    optional    string    body    需重试任务租户id。
  --use_new_backend
    optional    boolean    body    重试任务是否发往新架构。
```

## 请求示例

1. 执行 `hcloud MPC CreateRetryTranscodeTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateRetryTranscodeTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "create_time": "value",
    "end_time": "value",
    "task_id": "value",
    "task_type": "value",
    "tenant_id": "value",
    "use_new_backend": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC CreateRetryTranscodeTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
