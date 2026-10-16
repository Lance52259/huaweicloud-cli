# ShowIpdWorkItemFlow

查询工作项流程信息

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/work-item/{{issue_id}}/flow/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    path    工作项唯一ID。可以通过查询工作项列表或者查询树状工作项接口获取，响应消息体中的id字段的值就是工作项ID。
  --issue_category
    required    string    query    **参数解释**：
    工作项类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    支持多种工作项类型，使用英文逗号分隔，例如：category=IR,SR,AR。
    - 系统设备类项目：RR、SF、IR、SR、AR、Task、Bug
    - 独立软件类项目：RR、SF、IR、US、Task、Bug
    - 云服务类项目：RR、Epic、FE、US、Task、Bug
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud ProjectMan ShowIpdWorkItemFlow --cli-profile=profileName --project_id=value --issue_id=value --issue_category=value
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
  result.process_instance.id
    string    **参数解释**：
    工作项工作流实例ID。
    **取值范围**：
    不涉及。
  result.process_instance.flow_state
    integer    **参数解释**：
    工作流实例是否挂起。
    **取值范围**：
     1: 运行
     2: 挂起
  result.process_instance.workflow_entry_id
    string    **参数解释**：
    工作流入口ID。
    **取值范围**：
    不涉及。
  result.process_instance.category
    string    **参数解释**：
    工作流分类。
    **取值范围**：
    不涉及。
  result.process_nodes.[N].id
    string    节点ID
  result.process_nodes.[N].category
    string    节点类别
  result.process_nodes.[N].process_instance_id
    string    工作流实例ID
  result.process_nodes.[N].workflow_activity_id
    string    工作流活动ID
  result.process_nodes.[N].code
    string    节点编码
  result.process_nodes.[N].config.code
    string    节点编码
  result.process_nodes.[N].config.name
    string    节点名称
  result.process_nodes.[N].config.description
    string    节点描述
  result.process_nodes.[N].config.end
    boolean    是否为结束节点
  result.process_nodes.[N].config.last
    boolean    是否为最末节点
  result.process_nodes.[N].config.start
    boolean    是否为开始节点
  result.process_nodes.[N].config.enable_suspend
    boolean    是否允许挂起
  result.process_nodes.[N].config.extra_config.{*}
    object    节点扩展配置
  result.process_nodes.[N].config.static_rules.[N].{*}
    object    -
  result.process_nodes.[N].config.static_actions.{*}
    object    静态动作配置
  result.process_nodes.[N].config.any_status
    boolean    是否任意状态可流转
  result.process_nodes.[N].config.submit_can_operate
    boolean    提交时是否可操作
  result.process_nodes.[N].enable_suspend
    boolean    是否允许挂起
  result.current_process_node.id
    string    节点ID
  result.current_process_node.category
    string    节点类别
  result.current_process_node.process_instance_id
    string    工作流实例ID
  result.current_process_node.workflow_activity_id
    string    工作流活动ID
  result.current_process_node.code
    string    节点编码
  result.current_process_node.config.code
    string    节点编码
  result.current_process_node.config.name
    string    节点名称
  result.current_process_node.config.description
    string    节点描述
  result.current_process_node.config.end
    boolean    是否为结束节点
  result.current_process_node.config.last
    boolean    是否为最末节点
  result.current_process_node.config.start
    boolean    是否为开始节点
  result.current_process_node.config.enable_suspend
    boolean    是否允许挂起
  result.current_process_node.config.extra_config.{*}
    object    节点扩展配置
  result.current_process_node.config.static_rules.[N].{*}
    object    -
  result.current_process_node.config.static_actions.{*}
    object    静态动作配置
  result.current_process_node.config.any_status
    boolean    是否任意状态可流转
  result.current_process_node.config.submit_can_operate
    boolean    提交时是否可操作
  result.current_process_node.enable_suspend
    boolean    是否允许挂起
  result.next_flow.[N].code
    string    **参数解释**：
    流转线code。
    **取值范围**：
    不涉及。
  result.next_flow.[N].name
    string    **参数解释**：
    流转线名称。
    **取值范围**：
    不涉及。
  result.next_flow.[N].description
    string    **参数解释**：
    流转线描述信息。
    **取值范围**：
    不涉及。
  result.next_flow.[N].extra_config.[N].{*}
    object    -
  result.next_flow.[N].from_code
    string    **参数解释**：
    当前工作流节点code。
    **取值范围**：
    不涉及。
  result.next_flow.[N].to_code
    string    **参数解释**：
    目标工作流节点code。
    **取值范围**：
    不涉及。
  result.next_flow.[N].before_rule_configs.[N].code
    string    规则编码
  result.next_flow.[N].before_rule_configs.[N].open
    boolean    规则开关
  result.next_flow.[N].before_rule_configs.[N].config_value.[N].field_code
    string    字段编码
  result.next_flow.[N].before_rule_configs.[N].config_value.[N].value_type
    string    字段值类型
  result.next_flow.[N].before_rule_configs.[N].config_value.[N].field_operation
    string    字段操作类型
  result.next_flow.[N].before_rule_configs.[N].config_value.[N].field_value.ref_prop
    string    引用属性名
  result.next_flow.[N].before_rule_configs.[N].config_value.[N].field_value.setting_val_object.[N].{*}
    object    -
  result.next_flow.[N].before_rule_configs.[N].config_value.[N].required
    boolean    是否必填
  result.next_flow.[N].before_rule_configs.[N].config_value.[N].field_range.setting_val_object.[N].{*}
    object    -
  result.next_flow.[N].before_rule_validator.[N]
    array<string>    **参数解释**：
    流转前校验规则。
    **取值范围**：
    不涉及。
  result.next_flow.[N].after_rule_configs.[N].code
    string    规则编码
  result.next_flow.[N].after_rule_configs.[N].open
    boolean    规则开关
  result.next_flow.[N].after_rule_configs.[N].config_value.[N].field_code
    string    字段编码
  result.next_flow.[N].after_rule_configs.[N].config_value.[N].value_type
    string    字段值类型
  result.next_flow.[N].after_rule_configs.[N].config_value.[N].field_operation
    string    字段操作类型
  result.next_flow.[N].after_rule_configs.[N].config_value.[N].field_value.ref_prop
    string    引用属性名
  result.next_flow.[N].after_rule_configs.[N].config_value.[N].field_value.setting_val_object.[N].{*}
    object    -
  result.next_flow.[N].after_rule_configs.[N].config_value.[N].required
    boolean    是否必填
  result.next_flow.[N].after_rule_configs.[N].config_value.[N].field_range.setting_val_object.[N].{*}
    object    -
  result.fail_result
    string    **参数解释**：
    流转失败时的失败原因。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "string",
  "result": {
    "current_process_node": {
      "category": "string",
      "code": "string",
      "config": {
        "any_status": true,
        "code": "string",
        "description": "string",
        "enable_suspend": true,
        "end": true,
        "extra_config": {
          "{*}": {}
        },
        "last": true,
        "name": "string",
        "start": true,
        "static_actions": {
          "{*}": {}
        },
        "static_rules": [
          {
            "{*}": {}
          }
        ],
        "submit_can_operate": true
      },
      "enable_suspend": true,
      "id": "string",
      "process_instance_id": "string",
      "workflow_activity_id": "string"
    },
    "fail_result": "string",
    "next_flow": [
      {
        "after_rule_configs": [
          {
            "code": "string",
            "config_value": [
              {
                "field_code": "string",
                "field_operation": "string",
                "field_range": {
                  "setting_val_object": [
                    {
                      "{*}": {}
                    }
                  ]
                },
                "field_value": {
                  "ref_prop": "string",
                  "setting_val_object": [
                    {
                      "{*}": {}
                    }
                  ]
                },
                "required": true,
                "value_type": "string"
              }
            ],
            "open": true
          }
        ],
        "before_rule_configs": [
          {
            "code": "string",
            "config_value": [
              {
                "field_code": "string",
                "field_operation": "string",
                "field_range": {
                  "setting_val_object": [
                    {
                      "{*}": {}
                    }
                  ]
                },
                "field_value": {
                  "ref_prop": "string",
                  "setting_val_object": [
                    {
                      "{*}": {}
                    }
                  ]
                },
                "required": true,
                "value_type": "string"
              }
            ],
            "open": true
          }
        ],
        "before_rule_validator": [
          "string"
        ],
        "code": "__virtual_ALM240ja625m1ikrp5__2__Develop",
        "description": "null",
        "extra_config": [
          {
            "{*}": {}
          }
        ],
        "from_code": "Analyse",
        "name": "",
        "to_code": "Develop"
      }
    ],
    "process_instance": {
      "category": "string",
      "flow_state": 1,
      "id": "1166780148466413569",
      "workflow_entry_id": "string"
    },
    "process_nodes": [
      {
        "category": "string",
        "code": "string",
        "config": {
          "any_status": true,
          "code": "string",
          "description": "string",
          "enable_suspend": true,
          "end": true,
          "extra_config": {
            "{*}": {}
          },
          "last": true,
          "name": "string",
          "start": true,
          "static_actions": {
            "{*}": {}
          },
          "static_rules": [
            {
              "{*}": {}
            }
          ],
          "submit_can_operate": true
        },
        "enable_suspend": true,
        "id": "string",
        "process_instance_id": "string",
        "workflow_activity_id": "string"
      }
    ]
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
