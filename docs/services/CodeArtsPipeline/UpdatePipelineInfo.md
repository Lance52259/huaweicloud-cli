# UpdatePipelineInfo

修改流水线信息

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`PUT /v5/{{project_id}}/api/pipelines/{{pipeline_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipeline_id
    required    string    path    流水线ID
  --component_id
    optional    string    query    微服务ID
  --definition
    required    string    body    **参数解释**：
    流水线结构定义JSON。该字段结构复杂，建议使用页面编辑流水线后，从[查询流水线详情](ShowPipelineDetail.xml)接口获取。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --is_publish
    required    boolean    body    **参数解释**：
    是否为变更流水线。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：变更流水线。
    - false：非变更流水线。
    **默认取值**：
    不涉及。
  --name
    required    string    body    **参数解释**：
    流水线名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    仅包含中文、大小写英文字母、数字、'-'和'_'，且长度为[1,128]个字符。
    **默认取值**：
    不涉及。
  --agency_name
    optional    string    body    **参数解释**：
    委托名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cancel_strategy
    optional    object    body    **参数解释**：
    流水线取消运行策略。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --concurrency_control.concurrency_number
    optional    integer    body    **参数解释**：
    [流水线并发个数](tag:hws,hws_hk,hws_eu,ctc,cmcc,g42,sbc,hcs,hcs_site,hcs_sm,hcs_sitesm,fcs)[，最大并发受套餐和购买并发数限制](tag:hws,hws_hk,hws_eu,ctc,cmcc,g42,sbc)[。](tag:hws,hws_hk,hws_eu,ctc,cmcc,g42,sbc,hcs,hcs_site,hcs_sm,hcs_sitesm,fcs)
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --concurrency_control.create_time
    optional    integer    body    **参数解释**：
    创建时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --concurrency_control.enable
    optional    boolean    body    **参数解释**：
    是否启用。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：启用。
    - false：未启用。
    **默认取值**：
    不涉及。
  --concurrency_control.exceed_action
    optional    string    body    **参数解释**：
    超出并发数时排队策略。
    **约束限制**：
    不涉及。
    **取值范围**：
    - ABORT：忽略不执行。
    - QUEUE：排队等待。
    **默认取值**：
    不涉及。
  --concurrency_control.pipeline_id
    optional    string    body    **参数解释**：
    流水线ID，可以通过[查询流水线列表](ListPipelines.xml)接口，其中pipelines.pipelineId即为流水线ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符串。
    **默认取值**：
    不涉及。
  --concurrency_control.update_time
    optional    integer    body    **参数解释**：
    更新时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --confidentiality_code
    optional    string    body    **参数解释**：
    流水线密级code。
    **约束限制**：
    非涉密场景不涉及，涉密场景必填。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --description
    optional    string    body    **参数解释**：
    流水线描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    不超过1024字符。
    **默认取值**：
    不涉及。
  --disable_release_branch_management
    optional    boolean    body    **参数解释**：
    是否禁用自动生成阶段，仅变更流水线适用。默认值为false，即默认启用自动生成阶段。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：禁用自动生成阶段。
    - false：启用自动生成阶段。
    **默认取值**：
    false。
  --execution_plans.[N]
    optional    array<object>    body    **参数解释**：
    流水线执行计划列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --group_id
    optional    string    body    **参数解释**：
    流水线组ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，仅由数字和字母组成。
    **默认取值**：
    不涉及。
  --id
    optional    string    body    **参数解释**：
    复制场景使用，为原流水线ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，仅由数字和字母组成。
    **默认取值**：
    不涉及。
  --manifest_version
    optional    string    body    **参数解释**：
    流水线结构定义版本。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    3.0。
  --project_id
    optional    string    body    **参数解释**：
    项目ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，仅由数字和字母组成。
    **默认取值**：
    不涉及。
  --project_name
    optional    string    body    **参数解释**：
    项目名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --schedules.[N].days_of_week.[N]
    optional    array<integer>    body    **参数解释**：
    一周内具体执行日。周日至周六对应1-7。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --schedules.[N].enable
    optional    boolean    body    **参数解释**：
    是否启用。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --schedules.[N].name
    optional    string    body    **参数解释**：
    任务名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --schedules.[N].time_zone
    optional    string    body    **参数解释**：
    时区。
    **约束限制**：
    不涉及。
    **取值范围**：
    - "China Standard Time"。
    - "GMT Standard Time"。
    - "South Africa Standard Time"。
    - "Russian Standard Time"。
    - "SE Asia Standard Time"。 
    - "Singapore Standard Time"。
    - "Pacific SA Standard Time"。
    - "E. South America Standard Time"。 
    - "Central Standard Time (Mexico)"。
    - "Egypt Standard Time"。
    - "Saudi Arabia Standard Time"。
    **默认取值**：
    不涉及。
  --schedules.[N].type
    optional    string    body    **参数解释**：
    任务类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    只支持fixed。
    **默认取值**：
    不涉及。
  --schedules.[N].uuid
    optional    string    body    **参数解释**：
    定时任务ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --security_level
    optional    integer    body    **参数解释**：
    流水线涉密等级。
    **约束限制**：
    非涉密场景不涉及，涉密场景必填。
    **取值范围**：
    正整数（1为最低密级）。
    **默认取值**：
    不涉及。
  --sources.[N].params.alias
    optional    string    body    **参数解释**：
    代码仓别名。
    **约束限制**：
    不涉及。
    **取值范围**：
    仅支持输入大小写英文字母、数字、“_”，至多128个字符。
    **默认取值**：
    不涉及。
  --sources.[N].params.codehub_id
    optional    string    body    **参数解释**：
    CodeArts Repo代码仓ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.default_branch
    optional    string    body    **参数解释**：
    默认分支。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.endpoint_id
    optional    string    body    **参数解释**：
    代码源扩展点ID。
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
  --sources.[N].params.repo_name
    optional    string    body    **参数解释**：
    流水线源名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.ssh_git_url
    optional    string    body    **参数解释**：
    ssh_git链接地址，例如https://example.com/CloudPipelinezycs00001/2000.git。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.web_url
    optional    string    body    **参数解释**：
    网页url。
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
  --triggers.[N].callback_url
    optional    string    body    **参数解释**：
    回调链接，注册Webhook时生成。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --triggers.[N].endpoint_id
    optional    string    body    **参数解释**：
    代码源扩展点ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  --triggers.[N].events.[N].enable
    optional    boolean    body    **参数解释**：
    代码仓是否可用。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：代码仓可用。
    - false：代码仓不可用。
    **默认取值**：
    不涉及。
  --triggers.[N].events.[N].type
    optional    string    body    **参数解释**：
    事件类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - merge_request：MR 触发。
    - push：代码Push触发。
    - tag_push：标签触发。
    - issue：Gitee仓库ISSUE触发。
    - note：Gitee仓库评论触发。
    **默认取值**：
    不涉及。
  --triggers.[N].git_type
    optional    string    body    **参数解释**：
    git代码仓类型。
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
  --triggers.[N].git_url
    optional    string    body    **参数解释**：
    代码仓git链接。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --triggers.[N].hook_id
    optional    string    body    **参数解释**：
    系统生成的回调ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --triggers.[N].is_auto_commit
    optional    boolean    body    **参数解释**：
    是否自动提交。gitee仓库特有，webhook触发流水线后，自动添加评论。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是自动提交。
    - false：不是自动提交。
    **默认取值**：
    不涉及。
  --triggers.[N].pipeline_id
    optional    string    body    **参数解释**：
    流水线ID，可以通过[查询流水线列表](ListPipelines.xml)接口，其中pipelines.pipelineId即为流水线ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  --triggers.[N].repo_id
    optional    string    body    **参数解释**：
    Repo仓库ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --triggers.[N].security_token
    optional    string    body    **参数解释**：
    用户token，注册Webhook时生成。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --variable_group_ids.[N]
    optional    array<string>    body    **参数解释**：
    关联的通用参数组ID列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --variables.[N].description
    optional    string    body    **参数解释**：
    参数描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    最长1024字符。
    **默认取值**：
    不涉及。
  --variables.[N].is_reset
    optional    boolean    body    **参数解释**：
    是否重置。自增长参数被编辑，则使用编辑后的值，否则进行末位数字递增。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：使用编辑后的参数值。
    - false：使用自增长参数。
    **默认取值**：
    false。
  --variables.[N].is_runtime
    optional    boolean    body    **参数解释**：
    是否运行时设置参数。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是运行时设置参数。
    - false：不是运行时设置参数。
    **默认取值**：
    false。
  --variables.[N].is_secret
    optional    boolean    body    **参数解释**：
    是否私密参数。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是私密参数。
    - false：不是私密参数。
    **默认取值**：
    false。
  --variables.[N].latest_value
    optional    string    body    **参数解释**：
    最近一次运行的参数值。
    **约束限制**：
    不涉及。
    **取值范围**：
    最长8192字符。
    **默认取值**：
    不涉及。
  --variables.[N].limits.[N]
    optional    array<object>    body    **参数解释**：
    枚举值列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    每个枚举值不超过1024字符。
    **默认取值**：
    不涉及。
  --variables.[N].name
    optional    string    body    **参数解释**：
    自定义参数名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    仅支持大小写英文字母、数字、“_”，不超过128个字符。
    **默认取值**：
    不涉及。
  --variables.[N].pipeline_id
    optional    string    body    **参数解释**：
    流水线ID，可以通过[查询流水线列表](ListPipelines.xml)接口，其中pipelines.pipelineId即为流水线ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  --variables.[N].runtime_value
    optional    string    body    **参数解释**：
    流水线运行时设置参数的传入值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --variables.[N].sequence
    optional    integer    body    **参数解释**：
    参数序号，从1开始。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --variables.[N].type
    optional    string    body    **参数解释**：
    自定义参数类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - autoIncrement：自增长参数。
    - enum：枚举参数。
    - string：字符串参数。
    **默认取值**：
    不涉及。
  --variables.[N].value
    optional    string    body    **参数解释**：
    自定义参数默认值。
    **约束限制**：
    不涉及。
    **取值范围**：
    最长8192字符。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline UpdatePipelineInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline UpdatePipelineInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name": "value",
    "cancel_strategy": "value",
    "concurrency_control": {
      "concurrency_number": 4,
      "create_time": 1673495851000,
      "enable": false,
      "exceed_action": "ABORT",
      "pipeline_id": "847a5317086c41798469d0868535943a",
      "update_time": 1673495851000
    },
    "confidentiality_code": "value",
    "definition": "value",
    "description": "value",
    "disable_release_branch_management": true,
    "execution_plans": [
      {}
    ],
    "group_id": "value",
    "id": "value",
    "is_publish": true,
    "manifest_version": "value",
    "name": "value",
    "project_id": "value",
    "project_name": "value",
    "schedules": [
      {
        "days_of_week": [
          {}
        ],
        "enable": true,
        "name": "value",
        "time_zone": "value",
        "type": "value",
        "uuid": "value"
      }
    ],
    "security_level": 1,
    "sources": [
      {
        "params": {
          "alias": "",
          "codehub_id": 2111694089,
          "default_branch": "master",
          "endpoint_id": "",
          "git_type": "codehub",
          "git_url": "https://example.com/UnionSdkcsxm-wd00001/demo.git",
          "repo_name": "demo",
          "ssh_git_url": "git@example.com:UnionSdkcsxm-wd00001/demo.git",
          "web_url": ""
        },
        "type": "code"
      }
    ],
    "triggers": [
      {
        "callback_url": "value",
        "endpoint_id": "value",
        "events": [
          {
            "enable": true,
            "type": "value"
          }
        ],
        "git_type": "value",
        "git_url": "value",
        "hook_id": "value",
        "is_auto_commit": true,
        "pipeline_id": "value",
        "repo_id": "value",
        "security_token": "value"
      }
    ],
    "variable_group_ids": [
      {}
    ],
    "variables": [
      {
        "description": "value",
        "is_reset": true,
        "is_runtime": true,
        "is_secret": true,
        "latest_value": "value",
        "limits": [
          {}
        ],
        "name": "value",
        "pipeline_id": "value",
        "runtime_value": "value",
        "sequence": 1,
        "type": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "pipeline_id": "value",
    "project_id": "value"
  },
  "query": {
    "component_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline UpdatePipelineInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pipeline_id": "8bfbd69eac154a0da341705a36294aca"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
