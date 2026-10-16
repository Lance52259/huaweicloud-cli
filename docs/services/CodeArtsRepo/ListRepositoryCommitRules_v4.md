# ListRepositoryCommitRules

查看仓库提交规则

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/commit-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
