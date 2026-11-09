# CreateIpdIssueComments

为工作项创建评论、回复评论

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v1/ipdprojectservice/projects/{{project_id}}/issues/{{issue_id}}/comments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    path    工作项唯一ID。可以通过查询工作项列表或者查询树状工作项接口获取，响应消息体中的id字段的值就是工作项ID。
  --at
    optional    string    body    **参数解释**：
    评论时@他人的用户ID，填写此参数后会通知被@的用户，通知形式在需求管理-设置-工作项设置-通知设置中配置。
    **默认取值**：
    不涉及。
  --category
    optional    string    body    **参数解释**：
    评论类型。
    **取值范围**：
    - comment：评论
    - reply：回复
    - operation：系统操作（不支持创建）。
    **默认取值**：
    不涉及。
  --description
    optional    string    body    **参数解释**：
    评论内容，使用html标记语言。
    **默认取值**：
    不涉及。
  --issue_category
    optional    string    body    **参数解释**：
    评论关联的工作项类型。
    **默认取值**：
    不涉及。
  --parent_id
    optional    string    body    **参数解释**：
    评论的父ID，取值为需要回复的评论的ID。
    **约束限制**：
    回复评论时必填。
    **取值范围**：
    只支持CR。
    **默认取值**：
    不涉及。
  --root_id
    optional    string    body    **参数解释**：
    评论的根ID，取值为需要回复的首层评论的ID。
    **约束限制**：
    回复评论时必填，创建评论时不能填。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan CreateIpdIssueComments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan CreateIpdIssueComments --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "at": "c2d89e38a64a466f8f945f595df4402d",
    "category": "reply",
    "description": "\u003cp\u003e\u003cspan class=\"ql-mention-link\" data-mention-id=\"ForTest\" title=\"ForTest\" mentionchar=\"@\"\u003e﻿\u003cspan contenteditable=\"false\"\u003e@ForTest\u003c/span\u003e﻿\u003c/span\u003e\u0026nbsp;看下呢\u003c/p\u003e\u003cp\u003e\u003cimg src=\"/api/ipdproject/openapi/v1/projects/99719a734aee4f20aae8c8e3bbd4e365/imgs/7c3150ae977f49869ce7dfe63fbcefc4.png\" image-id=\"img10\" devui-editorx-image=\"true\" style=\"vertical-align: baseline;\"\u003e\u003c/p\u003e",
    "issue_category": "IR",
    "parent_id": "1223642621183123456",
    "root_id": "1223642621183123456"
  },
  "path": {
    "issue_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan CreateIpdIssueComments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    返回状态。
    **取值范围**：
    - success：响应成功
    - error：响应失败
  message
    string    **参数解释**：
    信息。
    **取值范围**：
    不涉及
  result.id
    string    **参数解释**：
    评论ID。
    **默认取值**：
    不涉及。
  result.category
    string    **参数解释**：
    评论类型。
    **取值范围**：
    - comment：评论
    - reply：回复
    - operation：系统操作。
    **默认取值**：
    不涉及。
  result.type
    string    **参数解释**：
    评论元数据类型。
    **取值范围**：
    固定为comment。
    **默认取值**：
    不涉及。
  result.top
    boolean    **参数解释**：
    是否显示在置顶区域。
    **取值范围**：
    - true：显示。
    - false： 不显示。
    **默认取值**：
    不涉及。
  result.top_time
    string    **参数解释**：
    置顶时间的unix时间戳，单位：毫秒。当有多条置顶评论时，最后置顶的评论显示在最上层。
    **默认取值**：
    不涉及。
  result.description
    string    **参数解释**：
    评论内容，表现形式为html标签。
    **默认取值**：
    不涉及。
  result.issue_id
    string    **参数解释**：
    评论关联的工作项ID。
    **默认取值**：
    不涉及。
  result.top_flag
    boolean    **参数解释**：
    当前评论是否被置顶。
    **取值范围**：
    - true：置顶。
    - false： 不置顶。
    **默认取值**：
    不涉及。
  result.created_by
    string    **参数解释**：
    评论创建人ID。
    **默认取值**：
    不涉及。
  result.created_date
    string    **参数解释**：
    评论创建时间。
    **默认取值**：
    不涉及。
  result.creator_info.user_id
    string    用户ID。
  result.creator_info.user_num_id
    integer    用户短ID。
  result.creator_info.user_name
    string    用户名称。
  result.creator_info.domain_id
    string    用户所属域ID。
  result.creator_info.domain_name
    string    租户名称。
  result.creator_info.nick_name
    string    用户昵称。
  result.creator_info.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.creator_info.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.creator_info.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.extend_attribute
    string    **参数解释**：
    评论的一些扩展属性，表现为json字符串。
    **默认取值**：
    不涉及。
  result.extend_attribute_obj.operator.user_id
    string    用户ID。
  result.extend_attribute_obj.operator.user_num_id
    integer    用户短ID。
  result.extend_attribute_obj.operator.user_name
    string    用户名称。
  result.extend_attribute_obj.operator.domain_id
    string    用户所属域ID。
  result.extend_attribute_obj.operator.domain_name
    string    租户名称。
  result.extend_attribute_obj.operator.nick_name
    string    用户昵称。
  result.extend_attribute_obj.operator.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.extend_attribute_obj.operator.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.extend_attribute_obj.operator.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.extend_attribute_obj.operator_id
    string    操作人Id
  result.extend_attribute_obj.action
    string    系统生成评论时执行的动作
  result.extend_attribute_obj.action_us
    string    系统生成评论时执行的动作(英文)
  result.extend_attribute_obj.object_type
    string    系统生成评论对应的对象类型
  result.extend_attribute_obj.pre_status_code
    string    工作项流转前的状态Code
  result.extend_attribute_obj.new_status_code
    string    工作项流转后的状态Code
  result.extend_attribute_obj.pre_status
    object    对象类型根据field_type_id值变化而变化。
    field_type_id=10001时，为StatusVO
    field_type_id=10007、10008时，为字符串
    field_type_id=10003、10004时，为日期时间
    field_type_id=10005、10006时，为数字
  result.extend_attribute_obj.new_status
    object    对象类型根据field_type_id值变化而变化。
    field_type_id=10001、10002时，为StatusVO
    field_type_id=10007、10008时，为字符串
    field_type_id=10003、10004时，为日期时间
    field_type_id=10005、10006时，为数字
    field_type_id=10009、10010时，为UserVO
  result.extend_attribute_obj.field_type
    string    字段类型
  result.extend_attribute_obj.field_type_id
    string    字段类型对应的Id
  result.extend_attribute_obj.display_name
    string    字段显示名
  result.extend_attribute_objs.[N].operator.user_id
    string    用户ID。
  result.extend_attribute_objs.[N].operator.user_num_id
    integer    用户短ID。
  result.extend_attribute_objs.[N].operator.user_name
    string    用户名称。
  result.extend_attribute_objs.[N].operator.domain_id
    string    用户所属域ID。
  result.extend_attribute_objs.[N].operator.domain_name
    string    租户名称。
  result.extend_attribute_objs.[N].operator.nick_name
    string    用户昵称。
  result.extend_attribute_objs.[N].operator.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.extend_attribute_objs.[N].operator.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.extend_attribute_objs.[N].operator.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.extend_attribute_objs.[N].operator_id
    string    操作人Id
  result.extend_attribute_objs.[N].action
    string    系统生成评论时执行的动作
  result.extend_attribute_objs.[N].action_us
    string    系统生成评论时执行的动作(英文)
  result.extend_attribute_objs.[N].object_type
    string    系统生成评论对应的对象类型
  result.extend_attribute_objs.[N].pre_status_code
    string    工作项流转前的状态Code
  result.extend_attribute_objs.[N].new_status_code
    string    工作项流转后的状态Code
  result.extend_attribute_objs.[N].pre_status
    object    对象类型根据field_type_id值变化而变化。
    field_type_id=10001时，为StatusVO
    field_type_id=10007、10008时，为字符串
    field_type_id=10003、10004时，为日期时间
    field_type_id=10005、10006时，为数字
  result.extend_attribute_objs.[N].new_status
    object    对象类型根据field_type_id值变化而变化。
    field_type_id=10001、10002时，为StatusVO
    field_type_id=10007、10008时，为字符串
    field_type_id=10003、10004时，为日期时间
    field_type_id=10005、10006时，为数字
    field_type_id=10009、10010时，为UserVO
  result.extend_attribute_objs.[N].field_type
    string    字段类型
  result.extend_attribute_objs.[N].field_type_id
    string    字段类型对应的Id
  result.extend_attribute_objs.[N].display_name
    string    字段显示名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "",
  "result": {
    "at": "",
    "category": "Comment",
    "created_by": "c2d89e38a64a466f8f945f595df4402d",
    "created_date": "1769674491368",
    "creator_info": {
      "domain_id": "aae03ca0d6814951980945b6eeca56cd",
      "domain_name": null,
      "nick_name": "ForTest",
      "role_code": "Project manager,project_admin",
      "role_id": "5c78db505ee3486bb91840023c8e6d6c,d40d48b766d74ad680be222c128498c9",
      "role_name": "项目经理,项目管理员",
      "user_id": "c2d89e38a64a466f8f945f595df4402d",
      "user_name": "ForTest",
      "user_num_id": null
    },
    "description": "\u003cp\u003e创建一个系统评论\u003c/p\u003e",
    "id": "1223666764846850049",
    "issue_id": "1223642181313880065",
    "top": false,
    "top_flag": false,
    "type": "comment"
  },
  "status": "success"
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
