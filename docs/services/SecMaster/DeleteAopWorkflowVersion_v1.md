# DeleteAopWorkflowVersion

删除流程版本

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/versions/{{version_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_id
    required    string    path    **参数解释**:
    流程版本ID
    **取值范围**:
    不涉及
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
```

## 请求示例

```bash
hcloud SecMaster DeleteAopWorkflowVersion/v1 --cli-profile=profileName --project_id=value --version_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    错误码
    **取值范围**:
    不涉及
  message
    string    **参数解释**:
    错误描述
    **取值范围**:
    不涉及
  success
    boolean    **参数解释**:
    是否成功
    **取值范围**:
    - true  成功
    - false 失败
  request_id
    string    **参数解释**:
    请求的ID
    **约束限制**:
    不涉及
  data.id
    string    **参数解释**:
    流程版本ID
    **约束限制**:
    不涉及
  data.version_id
    string    **参数解释**:
    流程版本ID
    **约束限制**:
    不涉及
  data.name
    string    **参数解释**:
    流程版本名字
    **约束限制**:
    不涉及
  data.aopworkflow_id
    string    **参数解释**:
    流程ID
    **约束限制**:
    不涉及
  data.description
    string    **参数解释**:
    流程版本的描述
    **取值范围**:
    不涉及
  data.project_id
    string    **参数解释**:
    租户的项目ID
    **约束限制**:
    不涉及
  data.owner_id
    string    **参数解释**:
    所有者ID
    **约束限制**:
    不涉及
  data.creator_id
    string    **参数解释**:
    创建者ID
    **取值范围**:
    不涉及
  data.creator_name
    string    **参数解释**:
    创建者的名称
    **取值范围**:
    不涉及
  data.create_time
    string    **参数解释**:
    创建时间
    **取值范围**:
    不涉及
  data.modifier_id
    string    **参数解释**:
    更新者的ID
    **取值范围**:
    不涉及
  data.modifier_name
    string    **参数解释**:
    更新者的名称
    **取值范围**:
    不涉及
  data.update_time
    string    **参数解释**:
    更新的时间
    **取值范围**:
    不涉及
  data.enabled
    boolean    **参数解释**:
    是否已启用
    **约束限制**:
    不涉及        
    **取值范围**:
    - true  已启用
    - false 未启用
    
    **默认值**: 
    false
  data.status
    string    **参数解释**:
    流程的状态
    - pending_submit 草稿
    - pending_approval 待审核
    - publishing 发布中
    - publish_failed 发布失败
    - not_activated 未激活
    - activated 已激活
    - rejected 审核拒绝
    
    **取值范围**:
    - pending_submit
    - pending_approval
    - publishing
    - publish_failed
    - not_activated
    - activated
    - rejected
  data.version
    string    **参数解释**:
    当前流程的版本
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  data.taskconfig
    string    **参数解释**:
    流程拓扑图的参数配置
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  data.taskflow
    string    **参数解释**:
    流程的拓扑图的BASE64编码
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  data.taskflow_type
    string    **参数解释**:
    流程的类型
    **约束限制**:
    不涉及        
    **取值范围**:
    - JSON
    
    **默认值**: 
    不涉及
  data.aop_type
    string    **参数解释**:
    流程的类型
    - NORMAL 通用
    - SURVEY 调查
    - HEMOSTASIS 止血
    - EASE 缓解
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - NORMAL
    - SURVEY
    - HEMOSTASIS
    - EASE
    
    **默认值**: 
    不涉及
  data.input
    string    **参数解释**:
    流程的输入
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  data.output
    string    **参数解释**:
    流程的输出
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  data.dataclass_id
    string    **参数解释**:
    数据类的ID
    **取值范围**:
    不涉及
  data.dataclass_name
    string    **参数解释**:
    数据类的名称
    **取值范围**:
    不涉及
  data.workspace_id
    string    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "aop_type": "NORMAL",
    "create_time": "2025-07-18T14:44:47.000Z+0800",
    "creator_id": "5857617f6b8b4981baef587c08ab8b68",
    "creator_name": "XXX",
    "dataclass_id": "e410ae50-43fa-343e-807a-a2a9edb8018e",
    "dataclass_name": "Alert",
    "description": "Aop workflow description Test",
    "enabled": false,
    "engine_type": "public_engine",
    "id": "c19470f3-5eaf-4572-82e8-2ff094495919",
    "modifier_id": "5857617f6b8b4981baef587c08ab8b68",
    "modifier_name": "XXX",
    "name": "Test_aop",
    "owner_id": "",
    "project_id": "f69081793d9e4ea8a2f479dcef961989",
    "update_time": "2025-07-18T14:55:32.000Z+0800",
    "version": "v1",
    "version_id": "1a7677d4-0638-4cde-a2af-fe1460a883d4",
    "workspace_id": "f44065f5-557b-4376-ae02-8c65ef1960f4"
  },
  "message": "",
  "request_id": "",
  "success": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
