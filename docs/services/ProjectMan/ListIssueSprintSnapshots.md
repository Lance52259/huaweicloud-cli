# ListIssueSprintSnapshots

根据工作项ID查询工作项快照列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/plan/snapshots/issues/{{issue_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    path    工作项唯一ID。可以通过查询工作项列表或者查询树状工作项接口获取，响应消息体中的id字段的值就是工作项ID。
```

## 请求示例

```bash
hcloud ProjectMan ListIssueSprintSnapshots --cli-profile=profileName --project_id=value --issue_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].title
    string    快照标题。
  result.[N].issue_id
    string    工作项ID。
  result.[N].snapshot2workitem
    object    快照记录工作项。键为工作项类型编码（如 Bug、IR），值为 IssueVO 对象或工作项ID字符串。
  result.[N].created_by.user_id
    string    用户ID。
  result.[N].created_by.user_num_id
    integer    用户短ID。
  result.[N].created_by.user_name
    string    用户名称。
  result.[N].created_by.domain_id
    string    用户所属域ID。
  result.[N].created_by.domain_name
    string    租户名称。
  result.[N].created_by.nick_name
    string    用户昵称。
  result.[N].created_by.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.[N].created_by.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.[N].created_by.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.[N].modified_by.user_id
    string    用户ID。
  result.[N].modified_by.user_num_id
    integer    用户短ID。
  result.[N].modified_by.user_name
    string    用户名称。
  result.[N].modified_by.domain_id
    string    用户所属域ID。
  result.[N].modified_by.domain_name
    string    租户名称。
  result.[N].modified_by.nick_name
    string    用户昵称。
  result.[N].modified_by.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.[N].modified_by.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.[N].modified_by.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.[N].category
    string    工作项类型。
  result.[N].description
    string    描述信息。
  result.[N].path
    string    工作项父子挂载路径。
  result.[N].region
    string    区域。
  result.[N].id
    string    快照ID。
  result.[N].tenant_id
    string    租户ID。
  result.[N].created_date
    string    快照创建时间，unix时间戳，单位：毫秒。
  result.[N].modified_date
    string    快照最后修改时间，unix时间戳，单位：毫秒。
  result.[N].domain_id
    string    项目空间ID。
  result.[N].type
    string    快照类型。
  result.[N].snap_base_info_id
    string    快照基础信息ID。
  result.[N].issue_category
    string    工作项类型编码。
  result.[N].parent_id
    string    父工作项ID。
  result.[N].root_id
    string    根工作项ID。
  result.[N].parent_full_path
    string    父工作项完整路径。
  result.[N].parent_path
    string    父工作项路径。
  result.[N].full_path
    string    工作项完整路径。
  result.[N].version_number
    integer    快照版本号。
  result.[N].deletable
    boolean    是否可删除。
  result.[N].category_name
    string    工作项类型名称。
  status
    string    请求状态。
  message
    string    请求失败信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "",
  "page": {
    "page_no": "1",
    "page_size": "20",
    "total": "1"
  },
  "result": [
    {
      "category": "issue_snap_item",
      "category_name": "工作项快照",
      "created_by": {
        "domain_id": "7e110bd5ff4e49fbacb683a2da7f79da",
        "nick_name": "",
        "role_code": "Project manager",
        "role_id": "1cf8f0078f6847ee8ccc23b24fe4267f",
        "role_name": "项目经理",
        "user_id": "029f95b680474fa396fcaba6a73954af",
        "user_name": "creq_chm2"
      },
      "created_date": "1783493846420",
      "deletable": true,
      "domain_id": "1276960103044919297",
      "full_path": "/1281629341017878528",
      "id": "1281629341017878528",
      "issue_category": "IR",
      "issue_id": "1278755202640818176",
      "modified_by": {
        "domain_id": "7e110bd5ff4e49fbacb683a2da7f79da",
        "nick_name": "",
        "role_code": "Project manager",
        "role_id": "1cf8f0078f6847ee8ccc23b24fe4267f",
        "role_name": "项目经理",
        "user_id": "029f95b680474fa396fcaba6a73954af",
        "user_name": "creq_chm2"
      },
      "modified_date": "1783493846420",
      "parent_full_path": null,
      "parent_id": null,
      "parent_path": null,
      "path": "/1281629341017878528",
      "region": "roma-dg-7",
      "root_id": "1281629341017878528",
      "snap_base_info_id": null,
      "snapshot2workitem": {
        "IR": {
          "assignee": {
            "domain_id": "7e110bd5ff4e49fbacb683a2da7f79da",
            "nick_name": "",
            "role_alias_name": "Project manager",
            "role_code": "Project manager",
            "role_id": "1cf8f0078f6847ee8ccc23b24fe4267f",
            "role_name": "项目经理",
            "user_id": "029f95b680474fa396fcaba6a73954af",
            "user_name": "creq_chm2"
          },
          "baseline": {
            "belong_definition_type": "5",
            "code": "baselined",
            "display_value": "已基线",
            "domain_id": "1276960103044919297",
            "field_id": "10106",
            "id": "1276960107109199903",
            "level": 1,
            "sequence": 2,
            "value": "baselined",
            "value_py": "baselined"
          },
          "break_status": {
            "belong_definition_type": "5",
            "code": "undecomposed",
            "display_value": "未分解",
            "domain_id": "1276960103044919297",
            "field_id": "10253",
            "id": "1276960107109199918",
            "level": 1,
            "sequence": 2,
            "value": "undecomposed",
            "value_py": "undecomposed"
          },
          "business_domain": {
            "belong_definition_type": "5",
            "code": "software",
            "display_value": "软件",
            "domain_id": "1276960103044919297",
            "field_id": "10024",
            "id": "1276960107109199972",
            "level": 1,
            "sequence": 1,
            "value": "software",
            "value_py": "rj"
          },
          "cascade_delete": "none",
          "category": "IR",
          "category_layer_id": "10001",
          "created_by": {
            "domain_id": "7e110bd5ff4e49fbacb683a2da7f79da",
            "nick_name": "",
            "role_alias_name": "Project manager",
            "role_code": "Project manager",
            "role_id": "1cf8f0078f6847ee8ccc23b24fe4267f",
            "role_name": "项目经理",
            "user_id": "029f95b680474fa396fcaba6a73954af",
            "user_name": "creq_chm2"
          },
          "created_date": "1782808598427",
          "descendants": "1278755202640818176",
          "description": "\u003cp\u003e【需求背景】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【需求价值】\u003c/p\u003e\u003cp\u003e\u003cbr\u003e\u003c/p\u003e\u003cp\u003e【需求详情】\u003c/p\u003e\u003cimg data-src=\"/api/ipdproject/v1/projects/9919c49270f24584bfd99cf468704688/imgs/63624517320d4df6953bd3a0e28fef13.png\" src=\"/api/ipdproject/v1/projects/9919c49270f24584bfd99cf468704688/imgs/63624517320d4df6953bd3a0e28fef13.png\" data-image-id=\"img0\" devui-editorx-image=\"true\" style=\"vertical-align: baseline;\"\u003e",
          "domain_id": {
            "category": "Project",
            "category_template_id": "10001",
            "created_by": "d3775f2d201f423f9eeaa0b06f8f1b8f",
            "created_date": "2026-06-25T17:43:33Z",
            "feature_template_id": "10001",
            "id": "1276960103044919297",
            "model_id": "10001",
            "modified_by": "d3775f2d201f423f9eeaa0b06f8f1b8f",
            "project_id": "9919c49270f24584bfd99cf468704688",
            "project_template_id": "10001",
            "state": "正在工作",
            "tenant_id": "7e110bd5ff4e49fbacb683a2da7f79da",
            "title": "IPD-系统设备类0625001"
          },
          "id": "1278755202640818176",
          "ir2feature": "",
          "ir2rr": "",
          "link": "",
          "modified_by": {
            "domain_id": "7e110bd5ff4e49fbacb683a2da7f79da",
            "nick_name": "",
            "role_alias_name": "Project manager,Project admin",
            "role_code": "Project manager,project_admin",
            "role_id": "1cf8f0078f6847ee8ccc23b24fe4267f,e8b7a70b3d0d4c639823889498e00afe",
            "role_name": "项目经理,项目管理员",
            "user_id": "d3775f2d201f423f9eeaa0b06f8f1b8f",
            "user_name": "creq_chm1"
          },
          "modified_date": "1783073007920",
          "need_break": {
            "belong_definition_type": "5",
            "code": "yes",
            "display_value": "是",
            "domain_id": "1276960103044919297",
            "field_id": "10164",
            "id": "1276960107109199995",
            "level": 1,
            "sequence": 1,
            "value": "yes",
            "value_py": "yes"
          },
          "number": "IR20260630026183",
          "path": "/1278755202640818176",
          "position_float": "9999999996.0678440000",
          "priority": {
            "belong_definition_type": "5",
            "code": "中",
            "display_value": "中",
            "domain_id": "1276960103044919297",
            "field_id": "10042",
            "id": "1276960107109199909",
            "level": 1,
            "sequence": 2,
            "value": "中",
            "value_py": "2"
          },
          "region": "roma-dg-7",
          "related_network_security": {
            "belong_definition_type": "5",
            "code": "no",
            "display_value": "否",
            "domain_id": "1276960103044919297",
            "field_id": "10258",
            "id": "1276960107109199878",
            "level": 1,
            "sequence": 2,
            "value": "no",
            "value_py": "no"
          },
          "root_id": "1278755202640818176",
          "state": "正在工作",
          "status": {
            "belong_definition_type": 3,
            "belonging": "START",
            "code": "Start",
            "created_by": "d3775f2d201f423f9eeaa0b06f8f1b8f",
            "created_date": "1782380614394",
            "definition_type": "5",
            "deletable": 1,
            "display_value": "初始",
            "displayable": 1,
            "editable": 1,
            "id": "1276960107478298626",
            "linkage_node_fields": false,
            "modified_by": "d3775f2d201f423f9eeaa0b06f8f1b8f",
            "modified_date": "1782380614394",
            "mutable": 1,
            "name": "初始",
            "position": 1,
            "space_id": "1276960103044919297",
            "title_py": "cs"
          },
          "status_modified_date": "1782808598494",
          "submitted_by": [
            {
              "domain_id": "7e110bd5ff4e49fbacb683a2da7f79da",
              "nick_name": "",
              "role_alias_name": "Project manager",
              "role_code": "Project manager",
              "role_id": "1cf8f0078f6847ee8ccc23b24fe4267f",
              "role_name": "项目经理",
              "user_id": "029f95b680474fa396fcaba6a73954af",
              "user_name": "creq_chm2"
            }
          ],
          "sum_workload_man_day": "12.0",
          "tenant_id": "7e110bd5ff4e49fbacb683a2da7f79da",
          "title": "IR-E2E追溯",
          "type": "requirement",
          "workitem2label": null
        },
        "id": "1278755202640818176"
      },
      "tenant_id": "7e110bd5ff4e49fbacb683a2da7f79da",
      "title": "IR v26.07.08.1",
      "type": "snapshot_item",
      "version_number": 1
    }
  ],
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
