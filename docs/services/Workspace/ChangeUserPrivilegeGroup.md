# ChangeUserPrivilegeGroup

批量修改用户权限组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/change-user-privilege-group`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktops.[N].desktop_id
    required    string    body    待修改的桌面ID。
  --desktops.[N].attach_user_infos.[N].domain
    optional    string    body    用户所属域。
  --desktops.[N].attach_user_infos.[N].type
    optional    string    body    对象类型，可选值为：
    - USER：用户。
    - GROUP：用户组。
  --desktops.[N].attach_user_infos.[N].user_name
    optional    string    body    桌面分配对象的名称，当type类型USER时填写用户名字；当type类型GROUP时填写用户组名称。
  --desktops.[N].attach_user_infos.[N].user_privilege_group
    optional    string    body    桌面用户所属的用户组。
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  --user_privilege_group
    optional    string    body    桌面用户所属的用户权限组。desktops参数中，各个桌面所属的未传的桌面用户将应用该权限组。
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
```

## 请求示例

1. 执行 `hcloud Workspace ChangeUserPrivilegeGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ChangeUserPrivilegeGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "desktops": [
      {
        "attach_user_infos": [
          {
            "domain": "value",
            "type": "value",
            "user_name": "value",
            "user_privilege_group": "value"
          }
        ],
        "desktop_id": "value"
      }
    ],
    "user_privilege_group": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ChangeUserPrivilegeGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
