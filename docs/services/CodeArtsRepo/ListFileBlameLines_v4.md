# ListFileBlameLines

获取文件追溯信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/blame`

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
  --file_path
    required    string    query    **参数解释：**
    文件路径。
    **取值范围：**
    字符串长度不少于1，不超过10000。
  --sha
    required    string    query    **参数解释：**
    分支名、tag名、提交ID。
```

## 请求示例

```bash
hcloud CodeArtsRepo ListFileBlameLines/v4 --cli-profile=profileName --repository_id=1 --file_path=value --sha=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].commit.id
    string    id
  [N].commit.message
    string    消息
  [N].commit.parent_ids.[N]
    array<string>    父节点提交ID
  [N].commit.authored_date
    string    创建该分支的时间
  [N].commit.author_name
    string    创建者名称
  [N].commit.author_email
    string    创建者邮箱
  [N].commit.committed_date
    string    代码提交的日期和时间
  [N].commit.committer_name
    string    提交者名称
  [N].commit.committer_email
    string    提交者邮箱
  [N].commit.open_gpg_verified
    boolean    是否打开gpg校验
  [N].commit.verification_status
    integer    验证状态
  [N].commit.gpg_primary_key_id
    string    GPG公钥的标识符
  [N].commit.name
    string    用户名
  [N].commit.gpg_nick_name
    string    昵称
  [N].commit.gpg_tenant_name
    string    租户名
  [N].commit.gpg_user_name
    string    特定GPG用户相关的信息
  [N].avatar_url
    string    **参数解释：**
    头像链接
    **取值范围：**
    不涉及。
  [N].lines.[N].lineNO
    integer    **参数解释：**
    文件行数
  [N].lines.[N].content
    string    **参数解释：**
    该行对应内容
  [N].nick_name
    string    **参数解释：**
    昵称
    **取值范围：**
    不涉及。
  [N].tenant_name
    string    **参数解释：**
    租户名称。
    **取值范围：**
    不涉及。
  [N].user_name
    string    **参数解释：**
    用户名。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "avatar_url": "",
    "commit": {
      "author_email": "aa@example.com",
      "author_name": "adad",
      "authored_date": "2025-06-14T06:53:58Z",
      "committed_date": "2025-06-14T06:53:58Z",
      "committer_email": "aa@example.com",
      "committer_name": "adad",
      "description": "提交信息",
      "gpg_nick_name": null,
      "gpg_primary_key_id": "87E44B5F42161434",
      "gpg_tenant_name": null,
      "gpg_user_name": null,
      "id": "92a2693452eea84d3c07850310a63028a82173d4",
      "message": "更新 dad",
      "name": "email.com",
      "open_gpg_verified": true,
      "parent_ids": "[test01,test02]",
      "verification_status": 1
    },
    "lines": [
      {
        "content": "adad",
        "lineNO": 2
      },
      {
        "content": "dad2",
        "lineNO": 3
      }
    ],
    "nick_name": "aaa",
    "tenant_name": "aaaa",
    "user_name": "aaaaa"
  }
]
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
