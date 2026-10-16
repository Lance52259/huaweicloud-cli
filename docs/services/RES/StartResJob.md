# StartResJob

执行独立的作业。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`POST /v2.0/{{project_id}}/workspaces/{{workspace_id}}/resources/{{resource_id}}/jobs/{{job_id}}/schedule-job`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    作业id。
  --resource_id
    required    string    path    资源id，可以为数据源id或场景id。
  --workspace_id
    required    string    path    工作空间id。
  --action
    optional    string    query    动作类型：
    - START，启动
    - STOP，停止
```

## 请求示例

1. 执行 `hcloud RES StartResJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RES StartResJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value",
    "resource_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

```bash
hcloud RES StartResJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    是否成功。
  message
    string    返回消息。
  error_code
    string    错误码（请求成功时，不返回此字段）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "Succeed to schedule job."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
