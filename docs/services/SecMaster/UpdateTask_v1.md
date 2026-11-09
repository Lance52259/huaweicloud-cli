# UpdateTask

更新待办的信息

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/tasks/{{task_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    **参数解释**:
    待办任务的ID
    **取值范围**:
    不涉及
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --action
    optional    string    body    **参数解释**:
    更新的待办动作
    - TERMINATE 终止待办
    - CONTINUE 继续执行
    - ADD_COMMENT 添加评论
    - DELETE_COMMENT 删除评论 
    - ADD_ATTACHMENT 添加附件
    - DELETE_ATTACHMENT 删除附件 
    
    **约束限制**:
    - TERMINATE 不涉及
    - CONTINUE 不涉及
    - ADD_COMMENT 需要和请求参数comment配合使用
    - DELETE_COMMENT 需要和请求参数comment_id配合使用 
    - ADD_ATTACHMENT 需要和请求参数attachment_id配合使用
    - DELETE_ATTACHMENT 需要和请求参数attachment_id配合使用  
    
    **取值范围**:
    - TERMINATE
    - CONTINUE
    - ADD_COMMENT
    - DELETE_COMMENT 
    - ADD_ATTACHMENT
    - DELETE_ATTACHMENT
    
    **默认值**: 
    ADD_ATTACHMENT 添加评论
  --attachment_id
    optional    string    body    附件id
  --comment
    optional    string    body    待办评论内容
  --comment_id
    optional    string    body    待办评论id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateTask/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateTask/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "TERMINATE",
    "attachment_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "comment": "string",
    "comment_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
  },
  "path": {
    "project_id": "value",
    "task_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    错误码，当请求成功时值为 "00000000"
    **取值范围**:
    不涉及
  message
    string    **参数解释**:
    错误信息的描述
    **取值范围**:
    不涉及
  request_id
    string    **参数解释**:
    请求的ID
    **约束限制**:
    不涉及
  success
    boolean    **参数解释**:
    是否成功
    **取值范围**:
    - true  成功
    - false 失败
  data.id
    string    **参数解释**:
    待办任务的ID
    **取值范围**:
    不涉及
  data.aopengine_task_id
    string    **参数解释**:
    待办任务的引擎任务Id
    **取值范围**:
    不涉及.
  data.name
    string    **参数解释**:
    待办任务的名称
    **取值范围**:
    不涉及
  data.project_id
    string    **参数解释**:
    待办任务的项目Id
    **取值范围**:
    不涉及
  data.description
    string    **参数解释**:
    待办任务的描述
    **取值范围**:
    不涉及
  data.create_time
    string    **参数解释**:
    待办的创建时间
    **取值范围**:
    不涉及
  data.creator_id
    string    **参数解释**:
    待办的创建者ID
    **取值范围**:
    system
  data.creator_name
    string    **参数解释**:
    待办的创建者名字
    **取值范围**:
    不涉及
  data.update_time
    string    **参数解释**:
    待办的更新时间
    **取值范围**:
    不涉及
  data.modifier_id
    string    **参数解释**:
    待办的修改者ID
    **取值范围**:
    system
  data.modifier_name
    string    **参数解释**:
    待办的修改者名字
    **取值范围**:
    不涉及
  data.approveuser_id
    string    **参数解释**:
    待办支持的审核人用户ID
    **取值范围**:
    不涉及
  data.approveuser_name
    string    **参数解释**:
    待办支持的审核人用户名字
    **取值范围**:
    不涉及
  data.approver
    string    **参数解释**:
    待办审核人用户名称
    **取值范围**:
    不涉及
  data.notes
    string    **参数解释**:
    待办的备注
    **取值范围**:
    不涉及
  data.definition_key
    string    **参数解释**:
    待办的节点流程拓扑图的KEY
    **取值范围**:
    不涉及
  data.note
    string    **参数解释**:
    待办的备注
    **取值范围**:
    不涉及
  data.due_date
    string    **参数解释**:
    待办的超期时间
    **取值范围**:
    默认为创建时间+15天
  data.action_id
    string    **参数解释**:
    待办的节点的流程或剧本ID
    当 business_type是WORKFLOWPUBLISH或者WORKFLOWNODEAPPROVE，此时为流程ID
    当 business_type是PLAYBOOKPUBLISH或者PLAYBOOKNODEAPPROVE，此时为剧本ID
    **取值范围**:
    不涉及
  data.action_version_id
    string    **参数解释**:
    待办的节点的流程或剧本版本ID
    当 business_type是WORKFLOWPUBLISH或者WORKFLOWNODEAPPROVE，此时为流程版本ID
    当 business_type是PLAYBOOKPUBLISH或者PLAYBOOKNODEAPPROVE，此时为剧本版本ID 
    **取值范围**:
    不涉及
  data.action_instance_id
    string    **参数解释**:
    待办的节点的流程或剧本的实例ID
    当 business_type是WORKFLOWNODEAPPROVE，此时为流程实例ID
    当 business_type是PLAYBOOKNODEAPPROVE，此时为剧本实例ID 
    **取值范围**:
    不涉及
  data.workspace_id
    string    **参数解释**:
    待办任务的空间ID
    **取值范围**:
    不涉及
  data.review_comments
    string    **参数解释**:
    待办任务审核意见
    **取值范围**:
    不涉及
  data.view_parameters
    string    **参数解释**:
    待办任务查看参数
    **取值范围**:
    不涉及
  data.handle_parameters
    string    **参数解释**:
    待办任务的人工处理参数
    **取值范围**:
    不涉及
  data.business_type
    string    **参数解释**:
    待办的业务类型
    - WORKFLOWPUBLISH 流程发布
    - WORKFLOWNODEAPPROVE 流程节点审核
    - PLAYBOOKPUBLISH 剧本发布
    - PLAYBOOKNODEAPPROVE 剧本节点审核
    
    **取值范围**:
    - WORKFLOWPUBLISH
    - WORKFLOWNODEAPPROVE
    - PLAYBOOKPUBLISH
    - PLAYBOOKNODEAPPROVE
  data.related_object
    string    **参数解释**:
    待办任务的关联的流程 or 剧本名称
    **取值范围**:
    不涉及
  data.attachment_id_list.[N]
    array<string>    **参数解释**:
    待办节点的附件ID列表
    **取值范围**:
    不涉及
  data.comments.[N].id
    string    **参数解释**:
    待办评论ID
    **取值范围**:
    不涉及
  data.comments.[N].message
    string    **参数解释**:
    待办评论信息
    **取值范围**:
    不涉及
  data.comments.[N].user_id
    string    **参数解释**:
    创建待办评论的用户ID
    **取值范围**:
    不涉及
  data.comments.[N].user_name
    string    **参数解释**:
    创建待办评论的用户名称
    **取值范围**:
    不涉及
  data.comments.[N].time
    integer    **参数解释**:
    创建待办评论的时间
    **取值范围**:
    不涉及
  data.status
    string    **参数解释**:
    待办的业务类型
    - waiting  待处理
    - canceled 已取消
    - finished 已完成
    
    **取值范围**:
    - waiting
    - canceled
    - finished
  data.due_handle
    string    **参数解释**:
    待办的到期处理方式
    - CONTINUE 继续执行
    - INTERRUPT 终止
    
    **取值范围**:
    - CONTINUE
    - INTERRUPT
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "action_id": "e1426fd5-bf48-3b71-8f8e-d5ca1047f68b",
    "action_instance_id": "xxxxx",
    "action_version_id": "0696648d-9d20-4e21-b1fd-24f9a6f4918c",
    "aopengine_task_id": "3e4c170e-7cc9-11f0-9216-fa163e209978",
    "approver": "",
    "approveuser_id": "",
    "approveuser_name": "",
    "attachment_id_list": [],
    "business_type": "PLAYBOOKNODEAPPROVE",
    "comments": [],
    "create_time": "2025-08-19T14:53:42.424Z+0800",
    "creator_id": "",
    "creator_name": "XXXX",
    "definition_key": "Activity_1xkg6ju",
    "description": "",
    "due_date": "2025-09-03T14:53:42.398Z+0800",
    "due_handle": "",
    "handle_parameters": "",
    "id": "3e4c170e-7cc9-11f0-9216-fa163e209978",
    "modifier_id": "",
    "modifier_name": "",
    "name": "test task",
    "notes": "006",
    "project_id": "15645222e8744afa985c93dab6341da6",
    "related_object": "test",
    "review_comments": "",
    "status": "waiting",
    "update_time": "2025-08-19T16:50:23.743Z+0800",
    "view_parameters": "",
    "workspace_id": "75645d0a-93b8-4a7f-a77c-e97009389445"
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
