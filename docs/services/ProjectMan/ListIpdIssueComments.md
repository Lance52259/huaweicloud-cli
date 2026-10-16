# ListIpdIssueComments

查询工作项的评论，包含用户创建的评论和系统创建的关键信息评论

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/issues/{{issue_id}}/comments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    path    工作项唯一ID。可以通过查询工作项列表或者查询树状工作项接口获取，响应消息体中的id字段的值就是工作项ID。
  --page_no
    required    integer    query    **参数解释**：
    分页索引。
    **约束限制**：
    不涉及
    **取值范围**：
    最小值1，最大值10000
    **默认取值**：
    1
  --page_size
    required    integer    query    **参数解释**：
    分页大小。
    **约束限制**：
    不涉及
    **取值范围**：
    最小值5，最大值200
    **默认取值**：
    200
  --category
    optional    string    query    **参数解释**：
    评论类型，支持多值，使用英文逗号分隔。
    **取值范围**：
    - comment：评论
    - reply：回复
    - operation：系统操作。
    **默认取值**：
    不涉及。
  --date_desc
    optional    boolean    query    **参数解释**：
    是否按创建日期倒序排列。
    **取值范围**：
    - true：按创建时间倒序排列。
    - false：按创建时间正序排列。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud ProjectMan ListIpdIssueComments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListIpdIssueComments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "issue_id": "value",
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "date_desc": true,
    "page_no": 1,
    "page_size": 1
  }
}
```

```bash
hcloud ProjectMan ListIpdIssueComments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    响应状态。
    **取值范围**：
    不涉及。
  message
    string    **参数解释**：
    响应信息。
    **取值范围**：
    不涉及。
  result.total
    integer    **参数解释**：
    符合过滤条件的工作项评论总数。
    **取值范围**：
    不涉及。
  result.comment_list.[N].id
    string    **参数解释**：
    评论ID。
    **默认取值**：
    不涉及。
  result.comment_list.[N].category
    string    **参数解释**：
    评论类型。
    **取值范围**：
    - comment：评论
    - reply：回复
    - operation：系统操作。
    **默认取值**：
    不涉及。
  result.comment_list.[N].type
    string    **参数解释**：
    评论元数据类型。
    **取值范围**：
    固定为comment。
    **默认取值**：
    不涉及。
  result.comment_list.[N].top
    boolean    **参数解释**：
    是否显示在置顶区域。
    **取值范围**：
    - true：显示。
    - false： 不显示。
    **默认取值**：
    不涉及。
  result.comment_list.[N].top_time
    string    **参数解释**：
    置顶时间的unix时间戳，单位：毫秒。当有多条置顶评论时，最后置顶的评论显示在最上层。
    **默认取值**：
    不涉及。
  result.comment_list.[N].description
    string    **参数解释**：
    评论内容，表现形式为html标签。
    **默认取值**：
    不涉及。
  result.comment_list.[N].issue_id
    string    **参数解释**：
    评论关联的工作项ID。
    **默认取值**：
    不涉及。
  result.comment_list.[N].top_flag
    boolean    **参数解释**：
    当前评论是否被置顶。
    **取值范围**：
    - true：置顶。
    - false： 不置顶。
    **默认取值**：
    不涉及。
  result.comment_list.[N].created_by
    string    **参数解释**：
    评论创建人ID。
    **默认取值**：
    不涉及。
  result.comment_list.[N].created_date
    string    **参数解释**：
    评论创建时间。
    **默认取值**：
    不涉及。
  result.comment_list.[N].creator_info.user_id
    string    用户ID。
  result.comment_list.[N].creator_info.user_num_id
    integer    用户短ID。
  result.comment_list.[N].creator_info.user_name
    string    用户名称。
  result.comment_list.[N].creator_info.domain_id
    string    用户所属域ID。
  result.comment_list.[N].creator_info.domain_name
    string    租户名称。
  result.comment_list.[N].creator_info.nick_name
    string    用户昵称。
  result.comment_list.[N].creator_info.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.comment_list.[N].creator_info.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.comment_list.[N].creator_info.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.comment_list.[N].extend_attribute
    string    **参数解释**：
    评论的一些扩展属性，表现为json字符串。
    **默认取值**：
    不涉及。
  result.comment_list.[N].extend_attribute_obj.operator.user_id
    string    用户ID。
  result.comment_list.[N].extend_attribute_obj.operator.user_num_id
    integer    用户短ID。
  result.comment_list.[N].extend_attribute_obj.operator.user_name
    string    用户名称。
  result.comment_list.[N].extend_attribute_obj.operator.domain_id
    string    用户所属域ID。
  result.comment_list.[N].extend_attribute_obj.operator.domain_name
    string    租户名称。
  result.comment_list.[N].extend_attribute_obj.operator.nick_name
    string    用户昵称。
  result.comment_list.[N].extend_attribute_obj.operator.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.comment_list.[N].extend_attribute_obj.operator.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.comment_list.[N].extend_attribute_obj.operator.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.comment_list.[N].extend_attribute_obj.operator_id
    string    操作人Id
  result.comment_list.[N].extend_attribute_obj.action
    string    系统生成评论时执行的动作
  result.comment_list.[N].extend_attribute_obj.action_us
    string    系统生成评论时执行的动作(英文)
  result.comment_list.[N].extend_attribute_obj.object_type
    string    系统生成评论对应的对象类型
  result.comment_list.[N].extend_attribute_obj.pre_status_code
    string    工作项流转前的状态Code
  result.comment_list.[N].extend_attribute_obj.new_status_code
    string    工作项流转后的状态Code
  result.comment_list.[N].extend_attribute_obj.pre_status
    object    对象类型根据field_type_id值变化而变化。
    field_type_id=10001时，为StatusVO
    field_type_id=10007、10008时，为字符串
    field_type_id=10003、10004时，为日期时间
    field_type_id=10005、10006时，为数字
  result.comment_list.[N].extend_attribute_obj.new_status
    object    对象类型根据field_type_id值变化而变化。
    field_type_id=10001、10002时，为StatusVO
    field_type_id=10007、10008时，为字符串
    field_type_id=10003、10004时，为日期时间
    field_type_id=10005、10006时，为数字
    field_type_id=10009、10010时，为UserVO
  result.comment_list.[N].extend_attribute_obj.field_type
    string    字段类型
  result.comment_list.[N].extend_attribute_obj.field_type_id
    string    字段类型对应的Id
  result.comment_list.[N].extend_attribute_obj.display_name
    string    字段显示名
  result.comment_list.[N].extend_attribute_objs.[N].operator.user_id
    string    用户ID。
  result.comment_list.[N].extend_attribute_objs.[N].operator.user_num_id
    integer    用户短ID。
  result.comment_list.[N].extend_attribute_objs.[N].operator.user_name
    string    用户名称。
  result.comment_list.[N].extend_attribute_objs.[N].operator.domain_id
    string    用户所属域ID。
  result.comment_list.[N].extend_attribute_objs.[N].operator.domain_name
    string    租户名称。
  result.comment_list.[N].extend_attribute_objs.[N].operator.nick_name
    string    用户昵称。
  result.comment_list.[N].extend_attribute_objs.[N].operator.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.comment_list.[N].extend_attribute_objs.[N].operator.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.comment_list.[N].extend_attribute_objs.[N].operator.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.comment_list.[N].extend_attribute_objs.[N].operator_id
    string    操作人Id
  result.comment_list.[N].extend_attribute_objs.[N].action
    string    系统生成评论时执行的动作
  result.comment_list.[N].extend_attribute_objs.[N].action_us
    string    系统生成评论时执行的动作(英文)
  result.comment_list.[N].extend_attribute_objs.[N].object_type
    string    系统生成评论对应的对象类型
  result.comment_list.[N].extend_attribute_objs.[N].pre_status_code
    string    工作项流转前的状态Code
  result.comment_list.[N].extend_attribute_objs.[N].new_status_code
    string    工作项流转后的状态Code
  result.comment_list.[N].extend_attribute_objs.[N].pre_status
    object    对象类型根据field_type_id值变化而变化。
    field_type_id=10001时，为StatusVO
    field_type_id=10007、10008时，为字符串
    field_type_id=10003、10004时，为日期时间
    field_type_id=10005、10006时，为数字
  result.comment_list.[N].extend_attribute_objs.[N].new_status
    object    对象类型根据field_type_id值变化而变化。
    field_type_id=10001、10002时，为StatusVO
    field_type_id=10007、10008时，为字符串
    field_type_id=10003、10004时，为日期时间
    field_type_id=10005、10006时，为数字
    field_type_id=10009、10010时，为UserVO
  result.comment_list.[N].extend_attribute_objs.[N].field_type
    string    字段类型
  result.comment_list.[N].extend_attribute_objs.[N].field_type_id
    string    字段类型对应的Id
  result.comment_list.[N].extend_attribute_objs.[N].display_name
    string    字段显示名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": null,
  "result": {
    "comment_list": [
      {
        "category": "Comment",
        "created_by": "a360371833bf4c558f796fd707b44daf",
        "created_date": "1742816089000",
        "creator_info": {
          "domain_id": "4e919d73499648e3b0292cd3cbef806a",
          "domain_name": "devcloud_devcloud_xxx_01",
          "nick_name": "测试账号",
          "role_code": null,
          "role_id": null,
          "role_name": null,
          "user_id": "a360371833bf4c558f796fd707b44daf",
          "user_name": "devcloud_devcloud_xxx_01",
          "user_num_id": 4091
        },
        "description": "\u003cp\u003e这是被置顶的评论\u003c/p\u003e",
        "id": "1111014460409032705",
        "issue_id": "1111014158531207168",
        "top": true,
        "top_flag": true,
        "top_time": "1742816095000",
        "type": "comment"
      },
      {
        "category": "Comment",
        "created_by": "a360371833bf4c558f796fd707b44daf",
        "created_date": "1742816089000",
        "creator_info": {
          "domain_id": "4e919d73499648e3b0292cd3cbef806a",
          "domain_name": "devcloud_devcloud_xxx_01",
          "nick_name": "测试账号",
          "role_code": null,
          "role_id": null,
          "role_name": null,
          "user_id": "a360371833bf4c558f796fd707b44daf",
          "user_name": "devcloud_devcloud_xxx_01",
          "user_num_id": 4091
        },
        "description": "\u003cp\u003e这是被置顶的评论\u003c/p\u003e",
        "id": "1111014460409032705",
        "issue_id": "1111014158531207168",
        "top": false,
        "top_flag": true,
        "top_time": "1742816095000",
        "type": "comment"
      },
      {
        "category": "Comment",
        "created_by": "a360371833bf4c558f796fd707b44daf",
        "created_date": "1742816073000",
        "creator_info": {
          "domain_id": "4e919d73499648e3b0292cd3cbef806a",
          "domain_name": "devcloud_devcloud_xxx_01",
          "nick_name": "测试账号",
          "role_code": null,
          "role_id": null,
          "role_name": null,
          "user_id": "a360371833bf4c558f796fd707b44daf",
          "user_name": "devcloud_devcloud_xxx_01",
          "user_num_id": 4091
        },
        "description": "\u003cp\u003e这是带at的评论\u0026nbsp;\u003cspan class=\"ql-mention-link\" title=\"landingzone_xwq\" mentionchar=\"@\"\u003e﻿\u003cspan contenteditable=\"false\"\u003e@landingzone_xwq\u003c/span\u003e﻿\u003c/span\u003e\u003c/p\u003e",
        "id": "1111014393723793409",
        "issue_id": "1111014158531207168",
        "top": false,
        "top_flag": false,
        "type": "comment"
      },
      {
        "category": "Comment",
        "created_by": "a360371833bf4c558f796fd707b44daf",
        "created_date": "1742816046000",
        "creator_info": {
          "domain_id": "4e919d73499648e3b0292cd3cbef806a",
          "domain_name": "devcloud_devcloud_xxx_01",
          "nick_name": "测试账号",
          "role_code": null,
          "role_id": null,
          "role_name": null,
          "user_id": "a360371833bf4c558f796fd707b44daf",
          "user_name": "devcloud_devcloud_xxx_01",
          "user_num_id": 4091
        },
        "description": "\u003cp\u003e这是带图片的评论\u003c/p\u003e\u003cp\u003e\u003cimg src=\"/api/ipdproject/openapi/v1/projects/4f967f6f05554273b0476da123e73b41/imgs/a152cf8e8a374ba38a971c2ac701c005.png\" style=\"vertical-align: baseline;\"\u003e\u003c/p\u003e",
        "id": "1111014282305118208",
        "issue_id": "1111014158531207168",
        "top": false,
        "top_flag": false,
        "type": "comment"
      },
      {
        "category": "Operation",
        "created_by": "a360371833bf4c558f796fd707b44daf",
        "created_date": "1742816017000",
        "creator_info": {
          "domain_id": "4e919d73499648e3b0292cd3cbef806a",
          "domain_name": "devcloud_devcloud_xxx_01",
          "nick_name": "测试账号",
          "role_code": null,
          "role_id": null,
          "role_name": null,
          "user_id": "a360371833bf4c558f796fd707b44daf",
          "user_name": "devcloud_devcloud_xxx_01",
          "user_num_id": 4091
        },
        "extend_attribute": "[{\"action\": \"保存 初始需求\", \"action_u_s\": \"Save Initial Requirement\", \"object_type\": \"status\", \"operator_id\": \"a360371833bf4c558f796fd707b44daf\", \"new_status_code\": \"Start\", \"pre_status_code\": \"_Start_\"}]",
        "extend_attribute_obj": {
          "action": "保存 初始需求",
          "action_us": "Save Initial Requirement",
          "display_name": "状态",
          "field_type": "STATUS",
          "field_type_id": "10001",
          "new_status": {
            "belong_definition_type": 3,
            "belonging": "START",
            "code": "Start",
            "created_by": "a360371833bf4c558f796fd707b44daf",
            "created_date": 1728467410000,
            "definition_type": "5",
            "deletable": 1,
            "display_value": "初始",
            "displayable": 1,
            "editable": 1,
            "id": "1050710945727160334",
            "linkage_node_fields": false,
            "modified_by": "a360371833bf4c558f796fd707b44daf",
            "modified_date": 1728467410000,
            "mutable": 1,
            "name": "初始",
            "position": 1,
            "title_py": "cs"
          },
          "new_status_code": "Start",
          "object_type": "status",
          "operator": {
            "ccbId": null,
            "description": null,
            "domain_id": "4e919d73499648e3b0292cd3cbef806a",
            "domain_name": "devcloud_devcloud_xxx_01",
            "has_removed": null,
            "image_id": null,
            "nick_name": "测试账号",
            "opinion": null,
            "owner": null,
            "region": null,
            "role_id": null,
            "role_name": null,
            "user_id": "a360371833bf4c558f796fd707b44daf",
            "user_name": "devcloud_devcloud_xxx_01",
            "user_num_id": 4091,
            "watcher": null
          },
          "operator_id": "a360371833bf4c558f796fd707b44daf",
          "pre_status": null,
          "pre_status_code": "_Start_"
        },
        "extend_attribute_objs": [
          {
            "action": "保存 初始需求",
            "action_us": "Save Initial Requirement",
            "display_name": "状态",
            "field_type": "STATUS",
            "field_type_id": "10001",
            "new_status": {
              "belong_definition_type": 3,
              "belonging": "START",
              "code": "Start",
              "created_by": "a360371833bf4c558f796fd707b44daf",
              "created_date": 1728467410000,
              "definition_type": "5",
              "deletable": 1,
              "display_value": "初始",
              "displayable": 1,
              "editable": 1,
              "id": "1050710945727160334",
              "linkage_node_fields": false,
              "modified_by": "a360371833bf4c558f796fd707b44daf",
              "modified_date": 1728467410000,
              "mutable": 1,
              "name": "初始",
              "position": 1,
              "space_id": "1050710945110597632",
              "title_py": "cs"
            },
            "new_status_code": "Start",
            "object_type": "status",
            "operator": {
              "ccbId": null,
              "description": null,
              "domain_id": "4e919d73499648e3b0292cd3cbef806a",
              "domain_name": "devcloud_devcloud_xxx_01",
              "has_removed": null,
              "image_id": null,
              "nick_name": "测试账号",
              "opinion": null,
              "owner": null,
              "region": null,
              "role_id": null,
              "role_name": null,
              "user_id": "a360371833bf4c558f796fd707b44daf",
              "user_name": "devcloud_devcloud_xxx_01",
              "user_num_id": 4091,
              "watcher": null
            },
            "operator_id": "a360371833bf4c558f796fd707b44daf",
            "pre_status": null,
            "pre_status_code": "_Start_"
          }
        ],
        "id": "1111014159198101507",
        "issue_id": "1111014158531207168",
        "top": false,
        "top_flag": false,
        "type": "comment"
      }
    ],
    "total": 4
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
