# ListDeploymentTasks

查询部署任务执行历史记录详情。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/{{application_id}}/deployments/{{deployment_id}}/historys/{{history_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --application_id
    required    string    path    应用ID。
  --deployment_id
    required    string    path    部署任务ID。
  --history_id
    required    string    path    部署历史ID。
  --server_id
    optional    string    query    部署服务器ID。
  --task_id
    optional    string    query    部署详情中每一个步骤的ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListDeploymentTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListDeploymentTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value",
    "deployment_id": "value",
    "history_id": "value"
  },
  "query": {
    "server_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListDeploymentTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "end_at": "2020-01-02 00:00:00",
      "history_id": "64f74bf0-486c-4bfb-9f4a-71992addfcf1",
      "out_put": "xxx",
      "out_put_param": "{}",
      "server_id": "90ac0a66-9407-4fd4-94e8-60fd7be8f371",
      "server_name": "ECS-001",
      "start_at": "2020-01-02 00:00:00",
      "status": "SUCCESS",
      "task_id": "64f74bf0-486c-4bfb-9f4a-71992addfcf1",
      "task_name": "上传软件包"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
