# ListTasks

查询待办列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/tasks`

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
  --business_type
    optional    string    query    **参数解释**:
    待办的业务类型
    - WORKFLOWPUBLISH 流程发布
    - WORKFLOWNODEAPPROVE 流程节点审核
    - PLAYBOOKPUBLISH 剧本发布
    - PLAYBOOKNODEAPPROVE 剧本节点审核
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - WORKFLOWPUBLISH
    - WORKFLOWNODEAPPROVE
    - PLAYBOOKPUBLISH
    - PLAYBOOKNODEAPPROVE
    
    **默认值**: 
    不涉及
  --creator_name
    optional    string    query    **参数解释**:
    待办的创建人
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --from_date
    optional    string    query    **参数解释**:
    起始时间，格式是 "yyyy-MM-dd'T'HH:mm:ss.SSS'Z'Z"
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    待办分页大小
    **约束限制**:
    不涉及        
    **取值范围**:
    1-100
    **默认值**: 
    10
  --name
    optional    string    query    **参数解释**:
    待办的任务名称
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --note
    optional    string    query    **参数解释**:
    待办的备注
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --offset
    optional    integer    query    **参数解释**:
    待办请求的偏移量
    **约束限制**:
    不涉及        
    **取值范围**:
    0-9999
    **默认值**: 
    0
  --query_type
    optional    string    query    **参数解释**:
    待办的分类
    - my_todo 待处理的待办
    - all_handled 已处理的待办 
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - my_todo
    - all_handled 
    
    **默认值**: 
    my_todo
  --sort_dir
    optional    string    query    **参数解释**:
    待办的排序方式
    - ASC 按照升序排序
    - DESC 按照降序排序
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - ASC
    - DESC
    
    **默认值**: 
    DESC
  --sort_key
    optional    string    query    **参数解释**:
    待办的排序字段
    - create_time 按照创建时间排序
    - update_time 按照更新时间排序
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - create_time
    - update_time
    
    **默认值**: 
    create_time
  --to_date
    optional    string    query    **参数解释**:
    的截止时间，格式是 "yyyy-MM-dd'T'HH:mm:ss.SSS'Z'Z"
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
```

## 请求示例

1. 执行 `hcloud SecMaster ListTasks/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListTasks/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "business_type": "value",
    "creator_name": "value",
    "from_date": "value",
    "limit": 1,
    "name": "value",
    "note": "value",
    "offset": 1,
    "query_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "to_date": "value"
  }
}
```

```bash
hcloud SecMaster ListTasks/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
  total
    number    **参数解释**:
    待办的总数
    **取值范围**:
    不涉及
  page
    number    **参数解释**:
    待办请求的偏移量
    **取值范围**:
    1-100
  size
    number    **参数解释**:
    待办的分页的大小
    **取值范围**:
    1-100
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
  data.[N].id
    string    **参数解释**:
    待办任务的ID
    **取值范围**:
    不涉及
  data.[N].aopengine_task_id
    string    **参数解释**:
    待办任务的引擎任务Id
    **取值范围**:
    不涉及.
  data.[N].name
    string    **参数解释**:
    待办任务的名称
    **取值范围**:
    不涉及
  data.[N].project_id
    string    **参数解释**:
    待办任务的项目Id
    **取值范围**:
    不涉及
  data.[N].description
    string    **参数解释**:
    待办任务的描述
    **取值范围**:
    不涉及
  data.[N].create_time
    string    **参数解释**:
    待办的创建时间
    **取值范围**:
    不涉及
  data.[N].creator_id
    string    **参数解释**:
    待办的创建者ID
    **取值范围**:
    system
  data.[N].creator_name
    string    **参数解释**:
    待办的创建者名字
    **取值范围**:
    不涉及
  data.[N].update_time
    string    **参数解释**:
    待办的更新时间
    **取值范围**:
    不涉及
  data.[N].modifier_id
    string    **参数解释**:
    待办的修改者ID
    **取值范围**:
    system
  data.[N].modifier_name
    string    **参数解释**:
    待办的修改者名字
    **取值范围**:
    不涉及
  data.[N].approveuser_id
    string    **参数解释**:
    待办支持的审核人用户ID
    **取值范围**:
    不涉及
  data.[N].approveuser_name
    string    **参数解释**:
    待办支持的审核人用户名字
    **取值范围**:
    不涉及
  data.[N].approver
    string    **参数解释**:
    待办审核人用户名称
    **取值范围**:
    不涉及
  data.[N].notes
    string    **参数解释**:
    待办的备注
    **取值范围**:
    不涉及
  data.[N].definition_key
    string    **参数解释**:
    待办的节点流程拓扑图的KEY
    **取值范围**:
    不涉及
  data.[N].note
    string    **参数解释**:
    待办的备注
    **取值范围**:
    不涉及
  data.[N].due_date
    string    **参数解释**:
    待办的超期时间
    **取值范围**:
    默认为创建时间+15天
  data.[N].action_id
    string    **参数解释**:
    待办的节点的流程或剧本ID
    当 business_type是WORKFLOWPUBLISH或者WORKFLOWNODEAPPROVE，此时为流程ID
    当 business_type是PLAYBOOKPUBLISH或者PLAYBOOKNODEAPPROVE，此时为剧本ID
    **取值范围**:
    不涉及
  data.[N].action_version_id
    string    **参数解释**:
    待办的节点的流程或剧本版本ID
    当 business_type是WORKFLOWPUBLISH或者WORKFLOWNODEAPPROVE，此时为流程版本ID
    当 business_type是PLAYBOOKPUBLISH或者PLAYBOOKNODEAPPROVE，此时为剧本版本ID 
    **取值范围**:
    不涉及
  data.[N].action_instance_id
    string    **参数解释**:
    待办的节点的流程或剧本的实例ID
    当 business_type是WORKFLOWNODEAPPROVE，此时为流程实例ID
    当 business_type是PLAYBOOKNODEAPPROVE，此时为剧本实例ID 
    **取值范围**:
    不涉及
  data.[N].workspace_id
    string    **参数解释**:
    待办任务的空间ID
    **取值范围**:
    不涉及
  data.[N].review_comments
    string    **参数解释**:
    待办任务审核意见
    **取值范围**:
    不涉及
  data.[N].view_parameters
    string    **参数解释**:
    待办任务查看参数
    **取值范围**:
    不涉及
  data.[N].handle_parameters
    string    **参数解释**:
    待办任务的人工处理参数
    **取值范围**:
    不涉及
  data.[N].business_type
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
  data.[N].related_object
    string    **参数解释**:
    待办任务的关联的流程 or 剧本名称
    **取值范围**:
    不涉及
  data.[N].attachment_id_list.[N]
    array<string>    **参数解释**:
    待办节点的附件ID列表
    **取值范围**:
    不涉及
  data.[N].comments.[N].id
    string    **参数解释**:
    待办评论ID
    **取值范围**:
    不涉及
  data.[N].comments.[N].message
    string    **参数解释**:
    待办评论信息
    **取值范围**:
    不涉及
  data.[N].comments.[N].user_id
    string    **参数解释**:
    创建待办评论的用户ID
    **取值范围**:
    不涉及
  data.[N].comments.[N].user_name
    string    **参数解释**:
    创建待办评论的用户名称
    **取值范围**:
    不涉及
  data.[N].comments.[N].time
    integer    **参数解释**:
    创建待办评论的时间
    **取值范围**:
    不涉及
  data.[N].status
    string    **参数解释**:
    待办的业务类型
    - waiting  待处理
    - canceled 已取消
    - finished 已完成
    
    **取值范围**:
    - waiting
    - canceled
    - finished
  data.[N].due_handle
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
  "data": [
    {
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
    }
  ],
  "message": "",
  "page": 1,
  "request_id": "",
  "size": 50,
  "success": true,
  "total": 1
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
