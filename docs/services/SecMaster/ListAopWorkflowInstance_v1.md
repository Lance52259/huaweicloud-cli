# ListAopWorkflowInstance

查询流程实例的列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --dataclass_id
    optional    string    query    **参数解释**:
    数据类的ID
    **约束限制**:
    不涉及              
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --dataobject_id
    optional    string    query    **参数解释**:
    触发流程对象的id
    **约束限制**:
    不涉及              
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --defence_id
    optional    string    query    **参数解释**:
    防线ID
    **约束限制**:
    不涉及              
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --from_date
    optional    string    query    **参数解释**:
    开始时间
    **约束限制**:
    不涉及              
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --id
    optional    string    query    **参数解释**:
    实例的ID
    **约束限制**:
    不涉及              
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --limit
    optional    integer    query    **参数解释：**
    数据量
    **约束限制：**
    1-100
    **取值范围：**
    不涉及
    **默认取值：**
    10
  --name
    optional    string    query    **参数解释**:
    实例的名字
    **约束限制**:
    不涉及              
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    0-10000
    **取值范围：**
    不涉及
    **默认取值：**
    0
  --playbook_id
    optional    string    query    **参数解释**:
    剧本ID
    **约束限制**:
    不涉及              
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --sort_dir
    optional    string    query    **参数解释：**
    排序顺序
    - ASC：升序
    - DESC：降序
    
    **约束限制：**
    不涉及
    **取值范围：**
    - ASC：升序
    - DESC：降序
    
    **默认取值：**
    DESC
  --sort_key
    optional    string    query    **参数解释：**
    排序字段，
    - create_time：创建时间
    - update_time：更新时间
    
    **约束限制：**
    不涉及
    **取值范围：**
    - create_time
    - update_time
    
    **默认取值：**
    create_time
  --status
    optional    string    query    **参数解释**:         
    流程实例的状态
    - RUNNING   运行中
    - FAILED    运行失败
    - FINISHED  运行结束
    - RETRYING  重试中
    - TERMINATING 终止中
    - TERMINATED  已终止
    
    **约束限制**:
    不涉及              
    **取值范围**:
    - RUNNING   
    - FAILED    
    - FINISHED  
    - RETRYING  
    - TERMINATING 
    - TERMINATED
    
    **默认值**: 
    不涉及
  --to_date
    optional    string    query    **参数解释**:
    截止时间
    **约束限制**:
    不涉及              
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --trigger_type
    optional    string    query    **参数解释**:         
    触发方式
    - DEBUG   调试触发
    - TIMER   定时触发
    - EVENT   事件触发
    - MANUAL  手动触发
    
    **约束限制**:
    不涉及              
    **取值范围**:
    - DEBUG
    - TIMER
    - EVENT
    - MANUAL
    
    **默认值**: 
    不涉及
  --workflow_id
    optional    string    query    **参数解释**:
    流程的ID
    **约束限制**:
    不涉及              
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
```

## 请求示例

1. 执行 `hcloud SecMaster ListAopWorkflowInstance/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListAopWorkflowInstance/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "dataclass_id": "value",
    "dataobject_id": "value",
    "defence_id": "value",
    "from_date": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "playbook_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "to_date": "value",
    "trigger_type": "value",
    "workflow_id": "value"
  }
}
```

```bash
hcloud SecMaster ListAopWorkflowInstance/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**:
    流程实例的个数
    **约束限制**:
    不涉及
  instances.[N].id
    string    **参数解释**:
    流程实例的ID
    **约束限制**:
    不涉及
  instances.[N].name
    string    **参数解释**:
    流程实例的名字
    **约束限制**:
    不涉及
  instances.[N].workflow.id
    string    **参数解释**:
    流程的ID
    **约束限制**:
    不涉及
  instances.[N].workflow.name
    string    **参数解释**:
    流程的中文名字
    **约束限制**:
    不涉及
  instances.[N].workflow.name_en
    string    **参数解释**:
    流程的英文名字
    **约束限制**:
    不涉及
  instances.[N].workflow.version
    string    **参数解释**:
    流程的版本
    **约束限制**:
    不涉及
  instances.[N].workflow.version_id
    string    **参数解释**:
    流程的版本ID
    **约束限制**:
    不涉及
  instances.[N].dataclass.en_name
    string    **参数解释**:
    数据类的英文名字
    **约束限制**:
    不涉及
  instances.[N].dataclass.id
    string    **参数解释**:
    数据类的ID
    **约束限制**:
    不涉及
  instances.[N].dataclass.name
    string    **参数解释**:
    数据类的中文名字
    **约束限制**:
    不涉及
  instances.[N].playbook.en_name
    string    **参数解释**:
    剧本英文名字
    **约束限制**:
    不涉及
  instances.[N].playbook.id
    string    **参数解释**:
    剧本的ID
    **约束限制**:
    不涉及
  instances.[N].playbook.name
    string    **参数解释**:
    剧本的名字
    **约束限制**:
    不涉及
  instances.[N].trigger_type
    string    **参数解释**:         
    触发方式
    **取值范围**:
    - DEBUG   调试触发
    - TIMER   定时触发
    - EVENT   事件触发
    - MANUAL  手动触发
  instances.[N].status
    string    **参数解释**:         
    流程实例的状态
    **取值范围**:
    - RUNNING   运行中
    - FAILED    运行失败
    - FINISHED  运行结束
    - RETRYING  重试中
    - TERMINATING 终止中
    - TERMINATED  已终止
  instances.[N].start_time
    string    **参数解释**:
    开始时间
    **约束限制**:
    不涉及
  instances.[N].end_time
    string    **参数解释**:
    结束时间
    **约束限制**:
    不涉及
  instances.[N].retry_count
    integer    **参数解释**:
    流程实例重试次数
    **约束限制**:
    不涉及
  instances.[N].defense_id
    string    **参数解释**:
    防线ID
    **约束限制**:
    不涉及
  instances.[N].dataobject_id
    string    **参数解释**:
    dataobject的ID
    **约束限制**:
    不涉及
  instances.[N].topology.audit_logs.[N].instance_type
    string    **参数解释**:
    流程图拓扑图的节点实例类型
    **取值范围**:
    - TASK
  instances.[N].topology.audit_logs.[N].action_id
    string    **参数解释**:
    流程拓扑图的节点ID
    **取值范围**:
    不涉及
  instances.[N].topology.audit_logs.[N].action_name
    string    **参数解释**:    
    流程拓扑图的节点名称
    **取值范围**:
    不涉及
  instances.[N].topology.audit_logs.[N].start_time
    string    **参数解释**:         
    流程图拓扑图的节点开始时间
    **取值范围**:
    - 不涉及
  instances.[N].topology.audit_logs.[N].end_time
    string    **参数解释**:         
    流程图拓扑图的节点结束时间
    **取值范围**:
    - 不涉及
  instances.[N].topology.audit_logs.[N].error_msg
    string    **参数解释**:         
    流程图拓扑图的节点错误信息
    **取值范围**:
    - 不涉及
  instances.[N].topology.audit_logs.[N].input
    string    **参数解释**:         
    流程图拓扑图的节点输入信息
    **取值范围**:
    - 不涉及
  instances.[N].topology.audit_logs.[N].output
    string    **参数解释**:         
    流程图拓扑图的节点输出信息
    **取值范围**:
    - 不涉及
  instances.[N].topology.audit_logs.[N].parent_instance_id
    string    **参数解释**:         
    流程图拓扑图的父实例ID
    **取值范围**:
    - 不涉及
  instances.[N].topology.audit_logs.[N].status
    string    **参数解释**:         
    流程图拓扑图的节点的状态
    **取值范围**:
    - RUNNING 运行中
    - FAILED  运行失败
    - FINISHED 运行结束
  instances.[N].topology.audit_logs.[N].succeed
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
  "count": 1,
  "instances": [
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
  ]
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
