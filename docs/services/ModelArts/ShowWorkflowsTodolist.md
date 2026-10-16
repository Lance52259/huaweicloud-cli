# ShowWorkflowsTodolist

获取Workflow待办列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/workflows/todolist`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

```bash
hcloud ModelArts ShowWorkflowsTodolist --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].time
    string    时间。
  items.[N].duration
    integer    运行时长。
  items.[N].workflow_id
    string    Workflow工作流ID。
  items.[N].workflow_name
    string    工作流名称。填写1-64位，仅包含英文、数字、下划线（_）和中划线（-），并且以英文开头的名称。
  items.[N].execution_id
    string    工作流执行ID。
  items.[N].step_name
    string    节点名称。
  items.[N].step_title
    string    节点的Title。
  items.[N].status
    string    状态。
  total
    integer    条目个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "duration": 366181,
      "execution_id": "837f989e-ff44-4089-90f5-ec6d790d339d",
      "status": "wait_inputs",
      "step_name": "service_step",
      "step_title": "install service",
      "time": "2022-10-28T15:31:43.409368+08:00",
      "workflow_id": "bd711470-e00f-422a-8da4-8a7fa06f4b8c",
      "workflow_name": "wf-test-service-xiahou"
    },
    {
      "duration": 366196,
      "execution_id": "2d235b72-c9e2-4277-9a10-b826746d38e7",
      "status": "wait_inputs",
      "step_name": "service_step",
      "step_title": "service_step",
      "time": "2022-10-28T15:31:28.753908+08:00",
      "workflow_id": "acf1a43e-3037-4e97-8438-d21fe38d31dd",
      "workflow_name": "workflow-service-infer2"
    },
    {
      "duration": 454391,
      "execution_id": "2d2affa3-892f-4b2f-87de-a22f8b8d018a",
      "status": "wait_inputs",
      "step_name": "condition_step",
      "step_title": "skip training",
      "time": "2022-10-27T15:01:33.644611+08:00",
      "workflow_id": "79232863-7d4c-4e36-af8a-b4030da7b525",
      "workflow_name": "MAssist_checkpoint_url_beta2_4dc3a098-2687-400a-a621-11fe1ff6542"
    },
    {
      "duration": 1059182,
      "execution_id": "0f2bb91c-3a60-49bd-a32e-190797d90ebd",
      "status": "wait_inputs",
      "step_name": "condition_step_test",
      "step_title": "condition_step_test",
      "time": "2022-10-20T15:01:42.650076+08:00",
      "workflow_id": "b94d87ad-ccc3-4d7a-ac3e-a4907ccf8247",
      "workflow_name": "MAssist_checkpoint_url2_c508a2ac-e146-42dd-8e5b-249dc4a117ee"
    },
    {
      "duration": 1059692,
      "execution_id": "2aa33bf2-7ddb-4401-adb9-627952a282e9",
      "status": "hold",
      "step_name": "labeling",
      "step_title": "data labeling",
      "time": "2022-10-20T14:53:13.05412+08:00",
      "workflow_id": "e6d01c2e-0ff7-42ea-a0da-363660b730bd",
      "workflow_name": "MAssist_checkpoint_url3_2086aa8f-09b7-4dae-b262-642d0d80519e"
    }
  ],
  "total": 5
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
