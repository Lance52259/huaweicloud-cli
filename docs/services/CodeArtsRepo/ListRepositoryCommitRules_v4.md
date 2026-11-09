# ListRepositoryCommitRules

查看仓库提交规则

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/commit-rules`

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
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

```bash
hcloud CodeArtsRepo ListRepositoryCommitRules/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    **参数解释：**
    主键ID。
    **取值范围：**
    不涉及。
  [N].repository_id
    integer    **参数解释：**
    仓库ID。
    **取值范围：**
    不涉及。
  [N].commit_message_regex
    string    **参数解释：**
    提交信息匹配规则。
  [N].commit_message_negative_regex
    string    **参数解释：**
    提交信息负面匹配规则。
  [N].prohibited_file_name_regex
    string    **参数解释：**
    禁止提交的文件名称。
  [N].author_email_regex
    string    **参数解释：**
    提交人邮箱地址。
  [N].max_file_size
    integer    **参数解释：**
    单文件大小限制（MB）。
  [N].allowed_max_file_size
    integer    **参数解释：**
    允许的最大单文件大小（MB）。
  [N].effective_date
    string    **参数解释：**
    规则生效时间。
  [N].binary_gate_enabled
    boolean    **参数解释：**
    是否禁止新增二进制文件（对特权用户无效）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，禁止新增二进制文件。
    - false，允许新增二进制文件。
  [N].privileged_users.[N].id
    integer    **参数解释：**
     用户id
    **约束限制：**
    不涉及。
  [N].privileged_users.[N].name
    string    **参数解释：**
     用户名称
    **约束限制：**
    不涉及。
  [N].privileged_users.[N].username
    string    **参数解释：**
     用户名
    **约束限制：**
    不涉及。
  [N].privileged_users.[N].state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active，激活。
    - blocked，禁用。
  [N].privileged_users.[N].service_license_status
    integer    **参数解释：**
     服务级权限状态 0：停用 1：启用
    **约束限制：**
    不涉及。
  [N].privileged_users.[N].name_cn
    string    **参数解释：**
     用户中文名称
    **约束限制：**
    不涉及。
  [N].privileged_users.[N].nick_name
    string    **参数解释：**
     用户昵称
    **约束限制：**
    不涉及。
  [N].privileged_users.[N].tenant_name
    string    **参数解释：**
     租户名称
    **约束限制：**
    不涉及。
  [N].allowed_modify_binary
    boolean    **参数解释：**
    是否允许修改二进制文件（对特权用户无效）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，允许修改二进制文件。
    - false，禁止修改二进制文件。
  [N].allowed_binary_file_name_regex
    string    **参数解释：**
    二进制文件白名单（可直接入库的文件）。
  [N].author_regex
    string    **参数解释：**
    提交人。
  [N].updated_at
    string    **参数解释：**
    更新时间。
  [N].name
    string    **参数解释：**
    规则名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  [N].branch_name
    string    **参数解释：**
    分支规则。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  [N].created_at
    string    **参数解释：**
    创建时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  [N].skip_rule_check
    boolean    **参数解释：**
    跳过规则检测。
    **约束限制：**
    仅CR仓库支持此参数。
  [N].skip_rule_end_date
    string    **参数解释：**
    跳过规则检测失效时间， 例如: 2025-8-19。
    **约束限制：**
    仅CR仓库支持此参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "allowed_binary_file_name_regex": "test",
    "allowed_max_file_size": 300,
    "allowed_modify_binary": true,
    "author_email_regex": "test",
    "author_regex": "test",
    "binary_gate_enabled": true,
    "branch_name": "2",
    "commit_message_negative_regex": "test",
    "commit_message_regex": "test",
    "created_at": "2025-06-20T17:37:55+08:00",
    "effective_date": "2025-01-14T20:13:56+08:00",
    "id": 169352,
    "max_file_size": 50,
    "name": "2",
    "privileged_users": [
      {
        "id": 9124,
        "name": "test_user",
        "name_cn": "test_user",
        "nick_name": "beta_dv",
        "service_license_status": null,
        "state": "active",
        "tenant_name": "test_tenant",
        "username": "test_user"
      }
    ],
    "prohibited_file_name_regex": "test",
    "repository_id": 2112035798,
    "updated_at": "2025-06-20T17:37:55+08:00"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
