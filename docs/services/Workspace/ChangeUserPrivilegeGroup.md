# ChangeUserPrivilegeGroup

批量修改用户权限组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/change-user-privilege-group`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ChangeUserPrivilegeGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ChangeUserPrivilegeGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "desktops": [
      {
        "attach_user_infos": [
          {
            "domain": "string",
            "type": "USER",
            "user_name": "string",
            "user_privilege_group": "string"
          }
        ],
        "desktop_id": "string"
      }
    ],
    "user_privilege_group": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ChangeUserPrivilegeGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
