# TransferGroup

移交代码组

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/groups/{{group_id}}/transfer`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    integer    path    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
    **默认取值：**
    不涉及。
  --owner_id
    required    integer    body    移交目标用户id
```

## 请求示例

```bash
hcloud CodeArtsRepo TransferGroup/v4 --cli-profile=profileName --group_id=1 --owner_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    代码组id
  full_name
    string    代码组全名称
  full_path
    string    代码组全路径
  my_role.id
    integer    成员id
  my_role.access_level
    integer    成员角色值
  my_role.role_namecn
    string    角色中文名称
  my_role.role_namen
    string    角色名称
  my_role.source_id
    integer    来源代码组id
  my_role.source_type
    string    来源类型
  my_role.user_id
    integer    用户id
  my_role.notification_level
    integer    提示级别
  my_role.created_at
    string    创建时间
  my_role.updated_at
    string    更新时间
  my_role.created_by_id
    integer    创建者id
  my_role.invite_email
    string    邀请邮箱
  my_role.invite_token
    string    邀请token
  my_role.invite_accepted_at
    string    邀请接受时间
  my_role.requested_at
    string    请求时间
  my_role.expires_at
    string    过期时间
  my_role.limited
    boolean    限制
  my_role.isProjectAdmin
    integer    是否为项目管理员
  my_role.isGroupCreator
    integer    是否为组织创建者
  my_role.isRepoCreator
    integer    是否仓库创建者
  my_role.roleShowFlag
    integer    展示标记
  name
    string    代码组名称
  parent_id
    integer    代码组父级id
  creator_id
    integer    代码组所有者id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "creator_id": 9124,
  "full_name": "2b4a0a1743fe45d4869aff725b8c8293 / group2 / group2.1",
  "full_path": "2b4a0a1743fe45d4869aff725b8c8293/group2/group2.1",
  "id": 2111892588,
  "my_role": {
    "access_level": "50",
    "created_at": "2025-02-19T00:32:17+08:00",
    "created_by_id": null,
    "expires_at": null,
    "id": 714996,
    "invite_accepted_at": null,
    "invite_email": null,
    "invite_token": null,
    "isGroupCreator": null,
    "isProjectAdmin": null,
    "isRepoCreator": null,
    "limited": false,
    "notification_level": 3,
    "requested_at": null,
    "roleShowFlag": null,
    "role_namecn": null,
    "role_namen": null,
    "source_id": 2111890734,
    "source_type": "Namespace",
    "updated_at": "2025-02-18T16:32:56+08:00",
    "user_id": 7574
  },
  "name": "group2.1",
  "parent_id": 2111892586
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
