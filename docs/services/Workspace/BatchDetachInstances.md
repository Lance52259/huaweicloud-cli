# BatchDetachInstances

批量将桌面和用户解绑。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/batch-detach`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktops.[N].desktop_id
    optional    string    body    分配的桌面ID。
  --desktops.[N].detach_user_infos.[N].domain
    optional    string    body    用户所属域。
  --desktops.[N].detach_user_infos.[N].type
    optional    string    body    对象类型，可选值为，默认值为USER：
    - USER：用户。
    - GROUP：用户组。
  --desktops.[N].detach_user_infos.[N].user_group
    optional    string    body    桌面用户所属的用户组。
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  --desktops.[N].detach_user_infos.[N].user_id
    optional    string    body    当type字段为USER时，填写用户id；当type字段为GROUP时，填写用户组id，后端服务会校验组id是否存在；
  --desktops.[N].detach_user_infos.[N].user_name
    optional    string    body    桌面解分配对象的名称，当type类型USER时填写用户名字；当type类型GROUP时填写用户组名称。
    - 当type类型USER时：桌面所属的用户，当桌面分配成功后此用户可以登录该桌面。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）。域类型为LITE_AD时，使用小写字母或者大写字母开头，长度范围为[1-20]。当域类型为LOCAL_AD时，用户名可以使用小写字母或者大写字母或者数字开头，长度范围为[1-64]。Windows桌面用户最长支持20个字符，Linux桌面用户最长支持64个字符。后端服务会校验用户名是否存在，并且用户名不能与机器名重复。
    - 当type类型GROUP时：只能为中文、字母、数字及特殊符号-_。
  --desktops.[N].is_detach_all_users
    optional    boolean    body    表示解关联所有用户：true，如果指定那么detach_user_infos会失效；指定解关联用户：false，通过detach_user_infos指定解关联的用户。
```

## 请求示例

1. 执行 `hcloud Workspace BatchDetachInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchDetachInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "desktops": [
      {
        "desktop_id": "value",
        "detach_user_infos": [
          {
            "domain": "value",
            "type": "value",
            "user_group": "value",
            "user_id": "value",
            "user_name": "value"
          }
        ],
        "is_detach_all_users": true
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchDetachInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  failed_operation_list.[N].desktop_id
    string    桌面ID。
  failed_operation_list.[N].desktop_name
    string    桌面名称。
  failed_operation_list.[N].error_code
    string    操作失败的错误码。
  failed_operation_list.[N].error_msg
    string    操作失败的原因描述。
  job_id
    string    任务ID,池桌面返回job_id,普通桌面job_id为空。
  success_job_ids.[N]
    array<string>    内部服务操作成功jobId
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed_operation_list": [],
  "job_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
