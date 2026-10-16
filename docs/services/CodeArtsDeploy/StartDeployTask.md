# StartDeployTask

根据部署任务id部署应用。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v2/tasks/{{task_id}}/start`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    部署任务id
  --params.[N]
    optional    array<string>    body    部署应用时传递的参数
  --record_id
    optional    string    body    应用的部署id，可通过record_id回滚至之前的部署状态。选中应用历史部署记录，在URL中获取
  --trigger_source
    optional    string    body    限制触发来源，0不限制任何部署请求来源，1时只允许通过流水线触发部署
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy StartDeployTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy StartDeployTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "params": [
      {}
    ],
    "record_id": "value",
    "trigger_source": "value"
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy StartDeployTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    部署记录id
  task_id
    string    部署任务id
  job_name
    string    执行任务名称
  app_component_list.[N].task_id
    string    部署任务id
  app_component_list.[N].app_id
    string    AOM应用id
  app_component_list.[N].app_name
    string    AOM应用名称
  app_component_list.[N].comp_id
    string    AOM应用组件id
  app_component_list.[N].comp_name
    string    AOM应用组件名称
  app_component_list.[N].domain_id
    string    租户id
  app_component_list.[N].region
    string    局点信息
  app_component_list.[N].state
    string    AOM应用组件是否生效，0表示初始化，1表示执行成功，已生效
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_component_list": [],
  "id": "0ee9c8e6a7dc44109541e53c6dccf47c",
  "job_name": "job_0ee9c8e6a7dc44109541e53c6dccf47c_1620810492008",
  "task_id": "d2dc947ec2424d8789bb3984bb3adf45"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
