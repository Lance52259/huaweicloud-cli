# ListMembers

获取仓库成员列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/members`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --action
    optional    string    query    **参数解释：**
    权限动作点, 不同权限点有不同的动作。
    **约束限制：**
    - repository：create,fork,delete,setting
    - code：push,download
    - member：create,update,delete
    - branch：create,delete
    - tag：create,delete
    - mr：create,update,comment,review,approve,merge,close,reopen
    - label：create,delete,update
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --permission
    optional    string    query    **参数解释：**
    权限点。
    **约束限制：**
    - repository，仓库。
    - code，代码。
    - member，成员。
    - branch，分支。
    - tag，Tag。
    - mr，MR。
    - label，标签。
  --search
    optional    string    query    **参数解释：**
    查询关键字，可模糊匹配用户名称、用户昵称、租户名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListMembers/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMembers/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "action": "value",
    "limit": 1,
    "offset": 1,
    "permission": "value",
    "search": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListMembers/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].user_id
    integer    用户id
  [N].user_iam_id
    string    用户iamId
  [N].user_name
    string    用户名称
  [N].user_nick_name
    string    用户昵称
  [N].tenant_name
    string    租户名称
  [N].tenant_id
    string    租户id
  [N].is_repo_creator
    integer    是否为仓库所有者
  [N].is_group_creator
    integer    是否为父代码组所有者
  [N].is_Project_admin
    integer    是否为项目管理员
  [N].project_role_name
    string    项目角色名称
  [N].repository_role_name
    string    仓库角色名称
  [N].repository_role_Id
    string    仓库角色id
  [N].member_source
    string    成员如果来自成员组，成员组名称
  [N].member_group_source
    string    成员如果来自上层代码组，代码组名称
  [N].member_source_id
    string    成员来源id —— 代码组id或者成员组id
  [N].service_license_status
    integer    成员服务级权限状态： 1-使用中、0-已停用
  [N].action_enabled
    boolean    是否有对应权限： true-有权限、false-无权限
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "action_enabled": true,
    "id": "5765703695634b32a2ad0016d8938281",
    "is_Project_admin": 1,
    "is_group_creator": 0,
    "is_repo_creator": 1,
    "member_group_source": "group name",
    "member_source": "user group name",
    "member_source_id": 2111842051,
    "project_role_name": "开发人员",
    "repository_role_Id": "4a6a226613c84c1199413983a63acf77",
    "repository_role_name": "开发人员",
    "service_license_status": 1,
    "tenant_id": "159b65b41ead484d8ddff250a4731781",
    "tenant_name": "tenant_example",
    "user_iam_id": "9ce763c569e54df38804944fe597ba72",
    "user_id": 10323,
    "user_name": "test_name",
    "user_nick_name": "test"
  }
]
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CH.00000001",
  "error_msg": "未识别到用户认证信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.00401008",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.00402000",
  "error_msg": "该仓库不存在,请检查后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
