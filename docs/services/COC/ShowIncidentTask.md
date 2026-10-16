# ShowIncidentTask

ShowIncidentTask 获取事件任务

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v2/incidents/{{incident_id}}/tasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --incident_id
    required    string    path    事件单ID
```

## 请求示例

```bash
hcloud COC ShowIncidentTask --cli-profile=profileName --incident_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
  data.[N].type
    string    节点类型
  data.[N].key
    string    节点KEY
  data.[N].name
    string    节点名称
  data.[N].state
    string    节点类型
  data.[N].operations.[N].task_id
    string    任务ID
  data.[N].operations.[N].key
    string    任务KEY
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "key": "userTaskHandle1",
      "name": "处理",
      "operations": [
        {
          "key": "commitSolution1",
          "name_cn": "提交解决方案",
          "name_en": "commitSolution1",
          "task_id": "19102976566880092186683"
        },
        {
          "key": "forwardOther1",
          "name_cn": "转发",
          "name_en": "forwardOther1",
          "task_id": "19102976566880092186683"
        },
        {
          "key": "AddRemark",
          "name_cn": "添加备注",
          "name_en": "AddRemark",
          "task_id": "19102976566880092186683"
        },
        {
          "key": "incidentChangeLevel1",
          "name_cn": "升降级",
          "name_en": "incidentChangeLevel1",
          "operate_tip_zh": "只有责任人可以操作",
          "task_id": "19102976566880092186683"
        },
        {
          "key": "incidentPause",
          "name_en": "incidentPause",
          "task_id": "19102976566880092186683"
        }
      ],
      "state": "running",
      "type": "OperateNode"
    }
  ],
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
