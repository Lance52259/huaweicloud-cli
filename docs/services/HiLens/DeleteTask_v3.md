# DeleteTask

删除作业。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/ai-mgr/deployments/{{deployment_id}}/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --deployment_id
    required    string    path    部署ID，从专业版HiLens控制台部署管理[获取部署列表](getDeploymentListUsingGET.xml)获取
  --task_id
    required    string    path    作业ID，从专业版HiLens控制台作业管理[获取作业列表](listTasksUsingGET.xml)获取
```

## 请求示例

```bash
hcloud HiLens DeleteTask/v3 --cli-profile=profileName --project_id=value --deployment_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    作业id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
