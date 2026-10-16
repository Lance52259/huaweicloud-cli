# ShowAopWorkflowInstance

查询流程实例的详情

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**:
    流程实例的ID
    **约束限制**:
    不涉及
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --show_topology
    optional    boolean    query    **参数解释**:
    是否查询流程拓扑图的信息
    - true 查询
    - false 不查询
    
    **约束限制**:
    不涉及              
    **取值范围**:
    - true
    - false
    
    **默认值**: 
    false
```

## 请求示例

```bash
hcloud SecMaster ShowAopWorkflowInstance/v1 --cli-profile=profileName --project_id=value --instance_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**:
    流程实例的ID
    **约束限制**:
    不涉及
  name
    string    **参数解释**:
    流程实例的名字
    **约束限制**:
    不涉及
  workflow.id
    string    **参数解释**:
    流程的ID
    **约束限制**:
    不涉及
  workflow.name
    string    **参数解释**:
    流程的中文名字
    **约束限制**:
    不涉及
  workflow.name_en
    string    **参数解释**:
    流程的英文名字
    **约束限制**:
    不涉及
  workflow.version
    string    **参数解释**:
    流程的版本
    **约束限制**:
    不涉及
  workflow.version_id
    string    **参数解释**:
    流程的版本ID
    **约束限制**:
    不涉及
  dataclass.en_name
    string    **参数解释**:
    数据类的英文名字
    **约束限制**:
    不涉及
  dataclass.id
    string    **参数解释**:
    数据类的ID
    **约束限制**:
    不涉及
  dataclass.name
    string    **参数解释**:
    数据类的中文名字
    **约束限制**:
    不涉及
  playbook.en_name
    string    **参数解释**:
    剧本英文名字
    **约束限制**:
    不涉及
  playbook.id
    string    **参数解释**:
    剧本的ID
    **约束限制**:
    不涉及
  playbook.name
    string    **参数解释**:
    剧本的名字
    **约束限制**:
    不涉及
  trigger_type
    string    **参数解释**:         
    触发方式
    **取值范围**:
    - DEBUG   调试触发
    - TIMER   定时触发
    - EVENT   事件触发
    - MANUAL  手动触发
  status
    string    **参数解释**:         
    流程实例的状态
    **取值范围**:
    - RUNNING   运行中
    - FAILED    运行失败
    - FINISHED  运行结束
    - RETRYING  重试中
    - TERMINATING 终止中
    - TERMINATED  已终止
  start_time
    string    **参数解释**:
    开始时间
    **约束限制**:
    不涉及
  end_time
    string    **参数解释**:
    结束时间
    **约束限制**:
    不涉及
  retry_count
    integer    **参数解释**:
    流程实例重试次数
    **约束限制**:
    不涉及
  defense_id
    string    **参数解释**:
    防线ID
    **约束限制**:
    不涉及
  dataobject_id
    string    **参数解释**:
    dataobject的ID
    **约束限制**:
    不涉及
  topology.audit_logs.[N].instance_type
    string    **参数解释**:
    流程图拓扑图的节点实例类型
    **取值范围**:
    - TASK
  topology.audit_logs.[N].action_id
    string    **参数解释**:
    流程拓扑图的节点ID
    **取值范围**:
    不涉及
  topology.audit_logs.[N].action_name
    string    **参数解释**:    
    流程拓扑图的节点名称
    **取值范围**:
    不涉及
  topology.audit_logs.[N].start_time
    string    **参数解释**:         
    流程图拓扑图的节点开始时间
    **取值范围**:
    - 不涉及
  topology.audit_logs.[N].end_time
    string    **参数解释**:         
    流程图拓扑图的节点结束时间
    **取值范围**:
    - 不涉及
  topology.audit_logs.[N].error_msg
    string    **参数解释**:         
    流程图拓扑图的节点错误信息
    **取值范围**:
    - 不涉及
  topology.audit_logs.[N].input
    string    **参数解释**:         
    流程图拓扑图的节点输入信息
    **取值范围**:
    - 不涉及
  topology.audit_logs.[N].output
    string    **参数解释**:         
    流程图拓扑图的节点输出信息
    **取值范围**:
    - 不涉及
  topology.audit_logs.[N].parent_instance_id
    string    **参数解释**:         
    流程图拓扑图的父实例ID
    **取值范围**:
    - 不涉及
  topology.audit_logs.[N].status
    string    **参数解释**:         
    流程图拓扑图的节点的状态
    **取值范围**:
    - RUNNING 运行中
    - FAILED  运行失败
    - FINISHED 运行结束
  topology.audit_logs.[N].succeed
    boolean    **参数解释**:         
    流程图拓扑图的节点是否成功
    **取值范围**:
    - true  成功
    - false 失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dataclass": {
    "id": "e410ae50-43fa-343e-807a-a2a9edb8018e",
    "name": "Alert"
  },
  "dataobject_id": "2462e8c3-e393-4af9-93b6-fe424c0b4e39",
  "defense_id": "",
  "end_time": "2025-07-18T15:11:04.577Z+0800",
  "id": "8eed56de-7aaf-4732-baaf-46c1bb11dc8f",
  "name": "ZFGJZDGB-20250718151103",
  "playbook": {
    "id": "3e966553-f53d-3d87-835e-7697e353876a",
    "name": "Automatic closing of repeated alerts"
  },
  "retry_count": 0,
  "start_time": "2025-07-18T15:11:03.000Z+0800",
  "status": "FINISHED",
  "trigger_type": "EVENT",
  "workflow": {
    "id": "4a6fe02f-b4b4-3b5f-8a11-6f22229e18db",
    "name": "Automatic closing of repeated alerts",
    "version": "v1",
    "version_id": "9f436a38-5c82-312b-aaba-b91a48e99086"
  }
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
