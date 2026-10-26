# StartResJob

执行独立的作业。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`POST /v2.0/{{project_id}}/workspaces/{{workspace_id}}/resources/{{resource_id}}/jobs/{{job_id}}/schedule-job`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud RES StartResJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RES StartResJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RES StartResJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
