# PutIpdChangeReviewFormV2

更新变更评审单，传参方式与portal页面一致。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v2/ipdprojectservice/projects/{{project_id}}/review/{{review_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --review_id
    required    string    path    评审单ID，评审单唯一标识。通过查询评审单列表（BR/GR）接口获取，响应消息体中的id字段的值就是评审单ID。
  --old_status
    optional    string    body    评审单更新前状态。 0~32个字符。
  --plan_end_date
    optional    string    body    计划完成时间，unix时间戳，单位：毫秒，示例："1759420799999"。
  --status
    optional    string    body    评审单目标流转状态。 0~32个字符。
```

## 请求示例

1. 执行 `hcloud ProjectMan PutIpdChangeReviewFormV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan PutIpdChangeReviewFormV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "old_status": "value",
    "plan_end_date": "value",
    "status": "value"
  },
  "path": {
    "project_id": "value",
    "review_id": "value"
  }
}
```

```bash
hcloud ProjectMan PutIpdChangeReviewFormV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    响应状态。
  message
    string    响应信息。
  result.id
    string    评审单ID。
  result.number
    string    评审单编号。
  result.state
    string    评审单的生命周期。
  result.title
    string    评审单标题。
  result.category
    string    评审单类别。
  result.created_by.id
    string    用户Id
  result.created_by.name
    string    用户名称
  result.created_by.nick_name
    string    用户昵称
  result.modified_by.id
    string    用户Id
  result.modified_by.name
    string    用户名称
  result.modified_by.nick_name
    string    用户昵称
  result.assigned_cc.[N].id
    string    用户Id
  result.assigned_cc.[N].name
    string    用户名称
  result.assigned_cc.[N].nick_name
    string    用户昵称
  result.created_time
    string    评审单创建时间戳。
  result.modified_time
    string    评审单最后修改时间戳。
  result.plan_end_date
    string    计划完成日期时间戳。
  result.plan_start_date
    string    计划开始日期时间戳。
  result.close_time
    string    评审单完成时间。
  result.status.id
    string    状态ID。
  result.status.belonging
    string    工作项的状态属性。
  result.status.display_value
    string    状态名。
  result.status.code
    string    状态唯一标识。
  result.status.created_by
    string    状态创建人。
  result.status.created_time
    string    状态创建时间。
  result.status.modified_by
    string    状态修改人。
  result.status.modified_time
    string    状态最近修改时间。
  result.status.category_code.[N]
    array<string>    状态被哪些工作项使用。
  result.description
    string    评审单描述。
  result.closed_time
    string    评审单完成时间。
  result.approver
    string    决策人ID。
  result.reviewer
    string    评审专家ID。
  result.cos.[N].after_change
    string    变更对象修改后内容。
  result.cos.[N].review_complete_time
    string    变更对象评审完成时间。
  result.cos.[N].review_phase_result
    string    变更对象评审阶段结果。
  result.cos.[N].review_time
    string    变更对象评审时间。
  result.cos.[N].before_change
    string    变更对象工作项修改前内容。
  result.cos.[N].category
    string    变更对象工作项类型，此处固定为CO。
  result.cos.[N].ccb_info.approval_time
    string    审批时间。
  result.cos.[N].ccb_info.category
    string    工作项类型，审批对象固定为CCB。
  result.cos.[N].ccb_info.ccb2review
    string    审批对象关联的评审单ID。
  result.cos.[N].ccb_info.co_id
    string    关联的变更对象ID。
  result.cos.[N].ccb_info.id
    string    审批对象ID。
  result.cos.[N].ccb_info.owner.id
    string    用户Id
  result.cos.[N].ccb_info.owner.name
    string    用户名称
  result.cos.[N].ccb_info.owner.nick_name
    string    用户昵称
  result.cos.[N].ccb_info.approval_comments
    string    审批意见。
  result.cos.[N].ccbs.[N].id
    string    用户Id
  result.cos.[N].ccbs.[N].name
    string    用户名称
  result.cos.[N].ccbs.[N].nick_name
    string    用户昵称
  result.cos.[N].change_type
    string    变更类型。
  result.cos.[N].co2review
    string    变更对象关联的评审单ID。
  result.cos.[N].created_by
    string    变更对象的创建人ID。
  result.cos.[N].created_date
    string    变更对象创建时间。
  result.cos.[N].description
    string    变更对象描述信息。
  result.cos.[N].id
    string    变更对象ID。
  result.cos.[N].issue_id
    string    变更对象关联的工作项ID。
  result.cos.[N].issue_number
    string    变更对象关联的工作项编号。
  result.cos.[N].issue_category
    string    变更对象关联的工作项类型。
  result.cos.[N].modified_by
    string    变更对象最后修改人ID。
  result.cos.[N].modified_date
    string    变更对象最后修改时间。
  result.cos.[N].opinions.[N].id
    string    用户Id
  result.cos.[N].opinions.[N].name
    string    用户名称
  result.cos.[N].opinions.[N].nick_name
    string    用户昵称
  result.cos.[N].opinion_comments.[N].category
    string    评审意见对象类型，固定为Opinion。
  result.cos.[N].opinion_comments.[N].co_id
    string    评审意见对象关联的变更对象ID。
  result.cos.[N].opinion_comments.[N].created_by.id
    string    用户Id
  result.cos.[N].opinion_comments.[N].created_by.name
    string    用户名称
  result.cos.[N].opinion_comments.[N].created_by.nick_name
    string    用户昵称
  result.cos.[N].opinion_comments.[N].created_date
    string    评审意见创建时间。
  result.cos.[N].opinion_comments.[N].curr_owner.id
    string    用户Id
  result.cos.[N].opinion_comments.[N].curr_owner.name
    string    用户名称
  result.cos.[N].opinion_comments.[N].curr_owner.nick_name
    string    用户昵称
  result.cos.[N].opinion_comments.[N].id
    string    评审意见对象ID。
  result.cos.[N].opinion_comments.[N].modified_date
    string    评审意见最后修改时间。
  result.cos.[N].opinion_comments.[N].review_comments
    string    评审意见。
  result.cos.[N].review_comments.[N].id
    string    评审意见对象ID。
  result.cos.[N].review_comments.[N].user_id
    string    评审用户ID。
  result.cos.[N].review_comments.[N].other_user_id
    string    其他用户Id（转他人）。
  result.cos.[N].review_comments.[N].result
    string    评审结果。
  result.cos.[N].review_comments.[N].comment
    string    评审意见。
  result.cos.[N].approval_comments.[N].id
    string    评审意见对象ID。
  result.cos.[N].approval_comments.[N].user_id
    string    评审用户ID。
  result.cos.[N].approval_comments.[N].other_user_id
    string    其他用户Id（转他人）。
  result.cos.[N].approval_comments.[N].result
    string    评审结果。
  result.cos.[N].approval_comments.[N].comment
    string    评审意见。
  result.cos.[N].reviewer.[N]
    array<string>    变更对象评审专家Id列表。
  result.cos.[N].approver.[N]
    array<string>    变更对象决策人ID数组。
  result.cos.[N].status
    string    变更对象状态。
  result.ccbs.[N].approval_time
    string    审批时间。
  result.ccbs.[N].category
    string    工作项类型，审批对象固定为CCB。
  result.ccbs.[N].ccb2review
    string    审批对象关联的评审单ID。
  result.ccbs.[N].co_id
    string    关联的变更对象ID。
  result.ccbs.[N].id
    string    审批对象ID。
  result.ccbs.[N].owner.id
    string    用户Id
  result.ccbs.[N].owner.name
    string    用户名称
  result.ccbs.[N].owner.nick_name
    string    用户昵称
  result.ccbs.[N].approval_comments
    string    审批意见。
  result.old_status.id
    string    状态ID。
  result.old_status.belonging
    string    工作项的状态属性。
  result.old_status.display_value
    string    状态名。
  result.old_status.code
    string    状态唯一标识。
  result.old_status.created_by
    string    状态创建人。
  result.old_status.created_time
    string    状态创建时间。
  result.old_status.modified_by
    string    状态修改人。
  result.old_status.modified_time
    string    状态最近修改时间。
  result.old_status.category_code.[N]
    array<string>    状态被哪些工作项使用。
  result.cc.[N].id
    string    用户Id
  result.cc.[N].name
    string    用户名称
  result.cc.[N].nick_name
    string    用户昵称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": null,
  "result": {
    "approver": null,
    "associatedocuments": [],
    "attachments": [],
    "category": "CR",
    "cc": [
      {
        "ccbId": null,
        "description": null,
        "domain_id": "4e919d73499648e3b0292cd3cbef806a",
        "domain_name": null,
        "has_removed": null,
        "image_id": null,
        "nick_name": "z00513727",
        "opinion": null,
        "owner": null,
        "region": null,
        "role_id": "5c428ed6459b4111bcae2de8ea5f4336",
        "role_name": "浏览者",
        "user_id": "08792f514500d2091f5dc008bf8ee0b7",
        "user_name": "test008",
        "user_num_id": null,
        "watcher": null
      },
      {
        "ccbId": null,
        "description": null,
        "domain_id": "4e919d73499648e3b0292cd3cbef806a",
        "domain_name": null,
        "has_removed": null,
        "image_id": null,
        "nick_name": "",
        "opinion": null,
        "owner": null,
        "region": null,
        "role_id": "5c428ed6459b4111bcae2de8ea5f4336",
        "role_name": "浏览者",
        "user_id": "f197aacc6d4c46b8bcd2b8e3bf971138",
        "user_name": "G30005585",
        "user_num_id": null,
        "watcher": null
      }
    ],
    "children": [],
    "closed_time": null,
    "cos": [],
    "cr2co": "",
    "created_by": {
      "ccbId": null,
      "description": null,
      "domain_id": "4e919d73499648e3b0292cd3cbef806a",
      "domain_name": null,
      "has_removed": null,
      "image_id": null,
      "nick_name": "CodeArts Doer",
      "opinion": null,
      "owner": null,
      "region": null,
      "role_id": "241ea3ccd25a441a91d948e62dc1302c,c0619788f1f5421b81c30083a0b3a26a",
      "role_name": "项目经理,项目管理员",
      "user_id": "a360371833bf4c558f796fd707b44daf",
      "user_name": "devcloud_devcloud_01",
      "user_num_id": null,
      "watcher": null
    },
    "created_date": "1754985194254",
    "description": "111",
    "domain_id": "1160948493073686528",
    "handing_cos": "",
    "id": "1162055387213373441",
    "modified_by": {
      "ccbId": null,
      "description": null,
      "domain_id": "4e919d73499648e3b0292cd3cbef806a",
      "domain_name": null,
      "has_removed": null,
      "image_id": null,
      "nick_name": "CodeArts Doer",
      "opinion": null,
      "owner": null,
      "region": null,
      "role_id": "241ea3ccd25a441a91d948e62dc1302c,c0619788f1f5421b81c30083a0b3a26a",
      "role_name": "项目经理,项目管理员",
      "user_id": "a360371833bf4c558f796fd707b44daf",
      "user_name": "devcloud_devcloud_01",
      "user_num_id": null,
      "watcher": null
    },
    "modified_date": "1756708695698",
    "multi_parent_id": "",
    "need_approval": true,
    "number": "CR20250812739484",
    "parents": [],
    "plan_end_date": "1759334399999",
    "plan_start_date": "1757952000000",
    "review_config": {
      "approval_roles": "241ea3ccd25a441a91d948e62dc1302c,c0619788f1f5421b81c30083a0b3a26a",
      "approval_type": 0,
      "project_need_approval": true,
      "ratio_value": null,
      "review_roles": "bbc80e4c2f5c4a3bb3f73faac744a883,107b73ca7834402ba15903bf182e6445,abeaf42190af4c338c3948d96fe3d871,0a353d02a6f1479c903bd8871762fea1,ef5c37da34164cc0bf38920f5b87b6c8,241ea3ccd25a441a91d948e62dc1302c,c0619788f1f5421b81c30083a0b3a26a,f40bc5b8e36249798072576276ee6dd5,ae187d881b574167bc1eaacae70aaf77,5604e92f78aa4946955ada93cc0df4d5,5c428ed6459b4111bcae2de8ea5f4336",
      "skip_decisioning": false
    },
    "review_times": "0",
    "review_type": null,
    "reviewer": null,
    "stage": "commit_phase",
    "state": "正在工作",
    "status": {
      "code": "Committed",
      "name": "待提交"
    },
    "sub_id": "",
    "title": "test212222-update",
    "type": "process_instance",
    "wikis": []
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
