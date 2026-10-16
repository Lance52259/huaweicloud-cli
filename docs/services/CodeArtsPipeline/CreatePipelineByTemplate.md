# CreatePipelineByTemplate

基于模板快速创建流水线及流水线内任务

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v3/templates/task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --flow.{*}.{*}
    required    string    body    **参数解释**：
    编排flow详情，描述流水线内各阶段任务的串并行关系。map类型数据，key为阶段名字，默认第一阶段initial，最后阶段为final，其余名字以'state_数字'标识。value为该阶段内任务
    (以'Task_数字'标识)以及后续阶段的标识。本字段为描述流水线基础编排数据之一，建议可通过流水线真实界面基于模板创建接口中获取。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --states.{*}.display_name
    required    string    body    任务在流水线页面展示名字
  --states.{*}.dsl_method
    required    string    body    流水线可挂载任务类型
  --states.{*}.execution_mode
    required    string    body    控制阶段下任务的串并行（type是task的execution_mode值为null，type是stage的execution_mode可选parallel（并行）或者serial（串行））
  --states.{*}.is_execute
    required    boolean    body    是否执行
  --states.{*}.is_manual_execution
    required    boolean    body    是否手动执行
  --states.{*}.is_show_codehub_url
    required    boolean    body    是否显示代码仓URL
  --states.{*}.job_id
    required    string    body    执行任务ID
  --states.{*}.job_name
    required    string    body    执行任务名字
  --states.{*}.job_parameter_validate
    required    boolean    body    任务参数是否校验
  --states.{*}.module_or_template_id
    required    string    body    模板任务ID
  --states.{*}.module_or_template_name
    required    string    body    模板任务名字
  --states.{*}.name
    required    string    body    任务名字
  --states.{*}.parameters.{*}
    required    object    body    任务参数，map类型数据
  --states.{*}.project_id
    required    string    body    任务所属项目ID
  --states.{*}.type
    required    string    body    任务类型
  --workflow.name
    required    string    body    **参数解释**：
    流水线名字
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --workflow.parameter.[N].description
    required    string    body    **参数解释**：
    流水线参数描述
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --workflow.parameter.[N].is_default
    required    boolean    body    **参数解释**：
    是否默认参数。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是默认参数。
    - false：不是默认参数。
    **默认取值**：
    不涉及。
  --workflow.parameter.[N].is_static
    required    boolean    body    **参数解释**：
    是否静态参数。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是静态参数。
    - false：不是静态参数。
    **默认取值**：
    不涉及。
  --workflow.parameter.[N].name
    required    string    body    **参数解释**：
    流水线参数名字
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --workflow.parameter.[N].param_type
    required    string    body    **参数解释**：
    流水线参数类型
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --workflow.parameter.[N].value
    required    string    body    **参数解释**：
    流水线参数值
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --workflow.project_id
    required    string    body    **参数解释**：
    项目ID
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --workflow.project_name
    required    string    body    **参数解释**：
    项目名字
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --workflow.source.[N].branch
    required    string    body    触发分支
  --workflow.source.[N].branch_list.[N]
    required    array<string>    body    分支列表
  --workflow.source.[N].branches.[N]
    required    array<string>    body    触发分支
  --workflow.source.[N].codehub_id
    required    string    body    源码仓ID
  --workflow.source.[N].codehub_name
    required    string    body    源码仓名字
  --workflow.source.[N].disable
    required    boolean    body    是否废弃
  --workflow.source.[N].git_url
    required    string    body    源码仓ssh地址
  --workflow.source.[N].hook_flag
    required    boolean    body    是否开启触发执行流水线功能
  --workflow.source.[N].init_id
    required    string    body    初始化ID
  --workflow.source.[N].scm_type
    required    string    body    源码仓来源
  --workflow.source.[N].web_url
    required    string    body    源码仓首页url
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline CreatePipelineByTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline CreatePipelineByTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "flow": {
      "{*}": {
        "{*}": "value"
      }
    },
    "states": {
      "{*}": {
        "display_name": "value",
        "dsl_method": "value",
        "execution_mode": "value",
        "is_execute": true,
        "is_manual_execution": true,
        "is_show_codehub_url": true,
        "job_id": "value",
        "job_name": "value",
        "job_parameter_validate": true,
        "module_or_template_id": "value",
        "module_or_template_name": "value",
        "name": "value",
        "parameters": {
          "{*}": "value"
        },
        "project_id": "value",
        "type": "value"
      }
    },
    "workflow": {
      "name": "value",
      "parameter": [
        {
          "description": "value",
          "is_default": true,
          "is_static": true,
          "name": "value",
          "param_type": "value",
          "value": "value"
        }
      ],
      "project_id": "value",
      "project_name": "value",
      "source": [
        {
          "branch": "value",
          "branch_list": [
            {}
          ],
          "branches": [
            {}
          ],
          "codehub_id": "value",
          "codehub_name": "value",
          "disable": true,
          "git_url": "value",
          "hook_flag": true,
          "init_id": "value",
          "scm_type": "value",
          "web_url": "value"
        }
      ]
    }
  }
}
```

```bash
hcloud CodeArtsPipeline CreatePipelineByTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "task_id": "eafaff0bf9094d3d8456d13dddf67b40"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
