# BatchAssociateInstances

预批量将桌面分配给用户。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/pre-batch-attach`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --assign_model.assign_dimension
    optional    string    body    分配的维度，当前支持
    
    - USER: “用户为维度”
    - DESKTOP:“桌面为维度”两种。
  --assign_model.desktop_assigin_user_num
    optional    integer    body    每个桌面自动分配的用户数，当子策略为 DESKTOP_ASSIGN_FIXED_USER 必填。
  --assign_model.desktop_name_policy_id
    optional    string    body    策略id，用于指定生成桌面名称策略，如果指定了桌面名称则优先使用指定的桌面名称。
  --assign_model.priority_strategy
    optional    string    body    优先分配的策略，策略名为规则为{维度}_{子策略}
    
    - USER_NO_DESKTOP:  用户维度-无桌面
    - USER_FIXED_DESKTOP_NUM: 用户维度-桌面个数固定
    - DESKTOP_ASSIGN_USER_PRIORITY： 桌面维度-用户优先
    - DESKTOP_ASSIGN_FIXED_USER： 桌面维度-固定用户
    - DESKTOP_ASSIGN_USERS_OR_GROUPS： 桌面维度-为每台桌面分配所选的所有用户（组）
    - FIXED_RELATION: 使用参数中的固定分配关系
  --assign_model.user_assigin_desktop_num
    optional    integer    body    每个用户自动分配桌面数，当子策略为 USER_NO_DESKTOP、USER_FIXED_DESKTOP_NUM必填。
  --desktops.[N].attach_user_infos.[N].domain
    optional    string    body    用户所属域。
  --desktops.[N].attach_user_infos.[N].type
    optional    string    body    对象类型，可选值为，默认值为USER：
    - USER：用户。
    - GROUP：用户组。
  --desktops.[N].attach_user_infos.[N].user_group
    optional    string    body    桌面用户所属的用户组。
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  --desktops.[N].attach_user_infos.[N].user_id
    optional    string    body    当type字段为USER时，填写用户id；当type字段为GROUP时，填写用户组id，后端服务会校验组id是否存在；
  --desktops.[N].attach_user_infos.[N].user_name
    optional    string    body    桌面分配对象的名称，当type类型USER时填写用户名字；当type类型GROUP时填写用户组名称。
    - 当type类型USER时：桌面所属的用户，当桌面分配成功后此用户可以登录该桌面。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）。域类型为LITE_AD时，使用小写字母或者大写字母开头，长度范围为[1-20]。当域类型为LOCAL_AD时，用户名可以使用小写字母或者大写字母或者数字开头，长度范围为[1-64]。Windows桌面用户最长支持20个字符，Linux桌面用户最长支持64个字符。后端服务会校验用户名是否存在，并且用户名不能与机器名重复。
    - 当type类型GROUP时：只能为中文、字母、数字及特殊符号-_。
  --desktops.[N].computer_name
    optional    string    body    桌面名，桌面名必须保证唯一。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）；以字母开头且不允许以中划线（-）结尾；长度范围为[1-15]。
  --desktops.[N].desktop_id
    optional    string    body    待分配的桌面ID。
  --desktops.[N].is_clear_data
    optional    boolean    body    该字段只有当解绑和绑定为同一个用户时生效。表示绑定时是否清理桌面数据，true：清理，false：不清理，默认值为true。
  --desktops.[N].user_email
    optional    string    body    合法用户邮箱，桌面分配成功后系统会通过发送邮件的方式通知用户。
  --desktops.[N].user_group
    optional    string    body    桌面用户所属的用户组,attach_user_infos为空时,必填,attach_user_infos优先级更高。
    
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  --desktops.[N].user_id
    optional    string    body    用户id。
  --desktops.[N].user_name
    optional    string    body    桌面所属的用户，当桌面分配成功后此用户可以登录该桌面。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）。域类型为LITE_AD时，使用小写字母或者大写字母开头，长度范围为[1-20]。当域类型为LOCAL_AD时，用户名可以使用小写字母或者大写字母或者数字开头，长度范围为[1-32]。Windows桌面用户最长支持20个字符，Linux桌面用户最长支持32个字符。用户名不能与分配的机器名重名。 attach_user_infos为空时,必填,attach_user_infos优先级更高
  --users.[N].domain
    optional    string    body    用户所属域。
  --users.[N].type
    optional    string    body    对象类型，可选值为，默认值为USER：
    - USER：用户。
    - GROUP：用户组。
  --users.[N].user_group
    optional    string    body    桌面用户所属的用户组。
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  --users.[N].user_id
    optional    string    body    当type字段为USER时，填写用户id；当type字段为GROUP时，填写用户组id，后端服务会校验组id是否存在；
  --users.[N].user_name
    optional    string    body    桌面分配对象的名称，当type类型USER时填写用户名字；当type类型GROUP时填写用户组名称。
    - 当type类型USER时：桌面所属的用户，当桌面分配成功后此用户可以登录该桌面。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）。域类型为LITE_AD时，使用小写字母或者大写字母开头，长度范围为[1-20]。当域类型为LOCAL_AD时，用户名可以使用小写字母或者大写字母或者数字开头，长度范围为[1-64]。Windows桌面用户最长支持20个字符，Linux桌面用户最长支持64个字符。后端服务会校验用户名是否存在，并且用户名不能与机器名重复。
    - 当type类型GROUP时：只能为中文、字母、数字及特殊符号-_。
```

## 请求示例

1. 执行 `hcloud Workspace BatchAssociateInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchAssociateInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "assign_model": {
      "assign_dimension": "value",
      "desktop_assigin_user_num": 1,
      "desktop_name_policy_id": "value",
      "priority_strategy": "value",
      "user_assigin_desktop_num": 1
    },
    "desktops": [
      {
        "attach_user_infos": [
          {
            "domain": "value",
            "type": "value",
            "user_group": "value",
            "user_id": "value",
            "user_name": "value"
          }
        ],
        "computer_name": "value",
        "desktop_id": "value",
        "is_clear_data": true,
        "user_email": "value",
        "user_group": "value",
        "user_id": "value",
        "user_name": "value"
      }
    ],
    "users": [
      {
        "domain": "value",
        "type": "value",
        "user_group": "value",
        "user_id": "value",
        "user_name": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchAssociateInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  assign_dimension
    string    分配的维度，当前支持“用户为维度”、“桌面为维度”两种。
  desktop.[N].desktop_name
    string    桌面名称。
  desktop.[N].desktop_id
    string    桌面id。
  desktop.[N].user_num
    integer    计划分配用户数。
  desktop.[N].user_name
    string    计划分配用户名称，如果有多个用逗号隔开。
  user.[N].user_name
    string    用户名称。
  user.[N].user_id
    string    桌面id。
  user.[N].desktop_num
    integer    计划分配桌面数。
  user.[N].desktop_name
    string    计划分配桌面名称，如果有多个用逗号隔开。
  desktops_attach_infos.[N].desktop_id
    string    待分配的桌面ID。
  desktops_attach_infos.[N].user_name
    string    桌面所属的用户，当桌面分配成功后此用户可以登录该桌面。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）。域类型为LITE_AD时，使用小写字母或者大写字母开头，长度范围为[1-20]。当域类型为LOCAL_AD时，用户名可以使用小写字母或者大写字母或者数字开头，长度范围为[1-32]。Windows桌面用户最长支持20个字符，Linux桌面用户最长支持32个字符。用户名不能与分配的机器名重名。 attach_user_infos为空时,必填,attach_user_infos优先级更高
  desktops_attach_infos.[N].user_id
    string    用户id。
  desktops_attach_infos.[N].user_email
    string    合法用户邮箱，桌面分配成功后系统会通过发送邮件的方式通知用户。
  desktops_attach_infos.[N].user_group
    string    桌面用户所属的用户组,attach_user_infos为空时,必填,attach_user_infos优先级更高。
    
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  desktops_attach_infos.[N].computer_name
    string    桌面名，桌面名必须保证唯一。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）；以字母开头且不允许以中划线（-）结尾；长度范围为[1-15]。
  desktops_attach_infos.[N].is_clear_data
    boolean    该字段只有当解绑和绑定为同一个用户时生效。表示绑定时是否清理桌面数据，true：清理，false：不清理，默认值为true。
  desktops_attach_infos.[N].attach_user_infos.[N].user_id
    string    当type字段为USER时，填写用户id；当type字段为GROUP时，填写用户组id，后端服务会校验组id是否存在；
  desktops_attach_infos.[N].attach_user_infos.[N].user_name
    string    桌面分配对象的名称，当type类型USER时填写用户名字；当type类型GROUP时填写用户组名称。
    - 当type类型USER时：桌面所属的用户，当桌面分配成功后此用户可以登录该桌面。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）。域类型为LITE_AD时，使用小写字母或者大写字母开头，长度范围为[1-20]。当域类型为LOCAL_AD时，用户名可以使用小写字母或者大写字母或者数字开头，长度范围为[1-64]。Windows桌面用户最长支持20个字符，Linux桌面用户最长支持64个字符。后端服务会校验用户名是否存在，并且用户名不能与机器名重复。
    - 当type类型GROUP时：只能为中文、字母、数字及特殊符号-_。
  desktops_attach_infos.[N].attach_user_infos.[N].domain
    string    用户所属域。
  desktops_attach_infos.[N].attach_user_infos.[N].user_group
    string    桌面用户所属的用户组。
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  desktops_attach_infos.[N].attach_user_infos.[N].type
    string    对象类型，可选值为，默认值为USER：
    - USER：用户。
    - GROUP：用户组。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "assign_dimension": "USER",
  "desktop": [],
  "user": [
    {
      "desktop_name": "MARKETNOUSER17",
      "desktop_num": 1,
      "user_id": "21bb9f13e6ff42fb96cd62489c446935",
      "user_name": "user1"
    },
    {
      "desktop_name": "MARKETNOUSER18",
      "desktop_num": 1,
      "user_id": "3f6cc4c5d1ff4a79ab826b7964e9ff5d",
      "user_name": "user2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
