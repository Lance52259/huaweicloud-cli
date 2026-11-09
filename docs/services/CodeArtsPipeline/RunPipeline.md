# RunPipeline

启动流水线

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/run`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipeline_id
    required    string    path    流水线ID
  --choose_jobs.[N]
    optional    array<string>    body    **参数解释**：
    流水线运行时选择的流水线任务。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --choose_stages.[N]
    optional    array<string>    body    **参数解释**：
    选择的流水线阶段。优先级高于choose_jobs，即stage未选择时，无视choose_jobs中该stage下的job。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --description
    optional    string    body    **参数解释**：
    流水线运行描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    不超过1024字符。
    **默认取值**：
    不涉及。
  --execution_plan_id
    optional    string    body    **参数解释**：
    使用哪一个执行方案运行流水线。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.alias
    optional    string    body    **参数解释**：
    代码仓别名，用户自定义，用于多仓时帮助区分系统参数。例如：A_REPO_COMMIT_ID，B_REPO_COMMIT_ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.build_params.build_type
    optional    string    body    **参数解释**：
    代码仓触发类型，包含branch-分支触发，tag-标签触发等。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.build_params.event_type
    optional    string    body    **参数解释**：
    流水线的触发方式。
    - Manual：手动触发。
    - Scheduler：定时任务。
    - MR：MR触发。
    - Push：Push事件触发。
    - CreateTag：Tag事件触发。
    - Issue：Issue触发。
    - Note：评论触发。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.build_params.tag
    optional    string    body    **参数解释**：
    流水线触发运行的标签。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.build_params.target_branch
    optional    string    body    **参数解释**：
    流水线触发运行分支。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.change_request_ids.[N]
    optional    array<string>    body    **参数解释**：
    执行变更流水线变更ID列表。可以通过[查询变更列表](ListChangeRequests.xml)接口，其中data.id即为变更ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.codehub_id
    optional    string    body    **参数解释**：
    CodeArts Repo代码仓ID。可以通过代码仓查询接口获取，代码仓的唯一标识。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.default_branch
    optional    string    body    **参数解释**：
    流水线执行时代码仓默认分支。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.endpoint_id
    optional    string    body    **参数解释**：
    代码源扩展点ID。可以通过[查询扩展点列表接口](ListEndpointsDetails.xml)获取，其中endpoints.uuid即为扩展点的唯一标识。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.git_type
    optional    string    body    **参数解释**：
    代码仓类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - codehub。
    - gitee。
    - github。
    - gitcode。
    - gitlab。
    **默认取值**：
    不涉及。
  --sources.[N].params.git_url
    optional    string    body    **参数解释**：
    Git仓库https地址，例如https://example.com/CloudPipelinezycs00001/2000.git。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].type
    optional    string    body    **参数解释**：
    流水线源类型，目前支持“code”、“artifact”等代码源类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sub_hook
    optional    boolean    body    **参数解释**：
    是否为子流水线触发。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --variables.[N].name
    optional    string    body    **参数解释**：
    参数名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --variables.[N].value
    optional    string    body    **参数解释**：
    参数值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不超过8192字符。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline RunPipeline --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline RunPipeline --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "choose_jobs": [
      {}
    ],
    "choose_stages": [
      {}
    ],
    "description": "版本发布",
    "execution_plan_id": "value",
    "sources": [
      {
        "params": {
          "alias": "value",
          "build_params": {
            "build_type": "branch",
            "event_type": "Manual",
            "tag": "value",
            "target_branch": "master"
          },
          "change_request_ids": [
            {}
          ],
          "codehub_id": 2111679719,
          "default_branch": "master",
          "endpoint_id": "value",
          "git_type": "codehub",
          "git_url": "https://example.com/CloudPipelinezycs00001/2000.git"
        },
        "type": "code"
      }
    ],
    "sub_hook": true,
    "variables": [
      {
        "name": "dfssda",
        "value": "fsaafsd"
      }
    ]
  },
  "path": {
    "pipeline_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline RunPipeline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_msg
    string    **参数解释**：
    流水线运行失败详情。
    **取值范围**：
    不涉及。
  pipeline_run_id
    string    **参数解释**：
    流水线运行实例ID，[启动流水线](RunPipeline.xml)接口的返回值即为流水线运行实例ID。
    **取值范围**：
    32位字符，仅由数字和字母组成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_msg": "string",
  "pipeline_run_id": "1ee78c63431f48b49cd727b49d47a4be"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
