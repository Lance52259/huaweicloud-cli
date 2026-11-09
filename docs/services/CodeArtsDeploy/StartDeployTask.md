# StartDeployTask

根据部署任务id部署应用。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v2/tasks/{{task_id}}/start`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy StartDeployTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy StartDeployTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "params": [
      {}
    ],
    "record_id": "5bf0a54f36b04ddda7b94470fee39307",
    "trigger_source": 0
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy StartDeployTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
