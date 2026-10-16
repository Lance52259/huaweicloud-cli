# ShowTaskDetails

获取TaurusDB异步任务详情。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/task-center-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：            
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --job_id
    required    string    query    **参数解释**：
    
    任务ID。
    
    **约束限制**： 
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --job_name
    required    string    query    **参数解释**：
    
    任务名称。
    
    **约束限制**： 
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowTaskDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowTaskDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "job_id": "value",
    "job_name": "value"
  }
}
```

```bash
hcloud GaussDB ShowTaskDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    **参数解释**：
    
    实例ID。
    
    **取值范围**：
    
    不涉及。
  instance_name
    string    **参数解释**：
    
    实例名称。
    
    **取值范围**：
    
    不涉及。
  job_id
    string    **参数解释**：
    
    任务ID。
    
    **取值范围**：
    
    不涉及。
  job_name
    string    **参数解释**：
    
    任务名称。
    
    **取值范围**：
    
    不涉及。
  status
    string    **参数解释**：
    
    任务状态。
    
    **取值范围**：
    
      - Pending：表示待执行。
      - Running：表示运行中。
      - Completed：表示已完成。
  sub_task_list.[N].sub_task_name
    string    **参数解释**：
    
    子任务名。
    
    **取值范围**：
    
    不涉及。
  sub_task_list.[N].percent
    string    **参数解释**：
    
    子任务进度百分比。
    
    **取值范围**：
    
    0-100。
  sub_task_list.[N].status
    string    **参数解释**：
    
    子任务状态。
    
    **取值范围**：
    
    - Pending：表示待执行。
    - Running：表示运行中。
    - Completed：表示已完成。
  sub_task_list.[N].remaining_time
    string    **参数解释**：
    
    剩余时间，单位为秒。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "a23fb62bd61e4e9e9636fd2225f395bein07",
  "instance_name": "taurusdb-12cd",
  "job_id": "866b2273-f5ce-44bd-bc10-949baeb22163",
  "job_name": "RestoreTaurusInInstanceToExisted",
  "sub_task_list": [
    {
      "percent": 19,
      "remaining_time": 66,
      "status": "complete",
      "sub_task_name": "INIT"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
