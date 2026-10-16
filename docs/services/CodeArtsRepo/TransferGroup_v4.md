# TransferGroup

移交代码组

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/groups/{{group_id}}/transfer`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
