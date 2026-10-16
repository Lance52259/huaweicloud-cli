# BatchTransferIpdWorkItemFlow

工作项流程批量流转

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v1/ipdprojectservice/projects/{{project_id}}/work-item/processes/transfer-batch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --is_recover
    optional    boolean    query    **参数解释**：
    是否覆盖对应字段。
    **约束限制**：
    不涉及
    **取值范围**：
    true:本开关开启时，当前弹窗的相应字段值将覆盖全部所选工作项的对应字段值。
    false:本开关关闭时，除「当前责任人」之外，所选工作项的对应字段如果已经有值，将保持原状，不会被当前弹窗的相应字段值覆盖。
    **默认取值**：
    false。
  --flow_code
    required    string    body    **参数解释**：
    工作项流转code。可以通过[查询工作项流程信息](ShowIssueWorkItemFlowDetail.xml)接口获取。
    响应消息体中的**next_flow**数组为工作流流转线，根据**from_code**当前状态和**to_code**目标状态找到匹配的流转线，流转线的**code**字段的值就是工作项流转code。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --issue_category
    required    string    body    **参数解释**：
    工作项类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    RR、IR、AR、SR、Bug、FE、Task、US、Epic、SF
    **默认取值**：
    不涉及。
  --id
    optional    string    body    **参数解释**：
    工作项唯一ID。可以通过[查询工作项列表](ListIpdProjectIssues.xml)或者[查询树状工作项](ShowIpdIssueTree.xml)接口获取，响应消息体中的**id**字段的值就是工作项ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --issue_ids.[N]
    optional    array<string>    body    **参数解释**：
    工作项唯一Id数组。可以通过[查询工作项列表](ListIpdProjectIssues.xml)或者[查询树状工作项](ShowIpdIssueTree.xml)接口获取，响应消息体中的**id**字段的值就是工作项ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --process_context.{*}
    optional    object    body    **参数解释**：
    流转中配置上下文信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud ProjectMan BatchTransferIpdWorkItemFlow --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan BatchTransferIpdWorkItemFlow --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "flow_code": "value",
    "id": "value",
    "issue_category": "value",
    "issue_ids": [
      {}
    ],
    "process_context": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_recover": true
  }
}
```

```bash
hcloud ProjectMan BatchTransferIpdWorkItemFlow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    状态码。
    **取值范围**：
    不涉及。
  message
    string    **参数解释**：
    响应信息。
    **取值范围**：
    不涉及。
  result.success_num
    integer    **参数解释**：
    批量操作成功条数。
    **取值范围**：
    不涉及。
  result.fail_num
    integer    **参数解释**：
    批量操作失败条数。
    **取值范围**：
    不涉及。
  result.failed.[N].id
    string    **参数解释**：
    工作项唯一ID。可以通过[查询工作项列表](ListIpdProjectIssues.xml)或者[查询树状工作项](ShowIpdIssueTree.xml)接口获取，响应消息体中的**id**字段的值就是工作项ID。
    **取值范围**：
    不涉及。
  result.failed.[N].category
    string    **参数解释**：
    工作项类型。
    **取值范围**：
    支持多种工作项类型，使用英文逗号分隔。
    - 系统设备类项目：RR、SF、IR、SR、AR、Task、Bug
    - 独立软件类项目：RR、SF、IR、US、Task、Bug
    - 云服务类项目：RR、Epic、FE、US、Task、Bug
  result.failed.[N].title
    string    **参数解释**：
    工作项标题。 
    **取值范围**：
    不涉及。
  result.failed.[N].number
    string    **参数解释**：
    工作项唯一编码number。 
    **取值范围**：
    不涉及。
  result.failed.[N].reason
    string    **参数解释**：
    操作失败原因。 
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "string",
  "result": {
    "fail_num": 0,
    "failed": [
      {
        "category": "Bug",
        "id": "1096034499808894976",
        "number": "BUG20250211986398",
        "reason": "当前状态已被异步流转，无法流转到目标状态",
        "title": "这是工作项标题"
      }
    ],
    "success_num": 0
  },
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02174103",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
