# ShowFile

查看文件属性与内容

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/file`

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
  --ref
    optional    string    query    **参数解释：**
    引用，可以是分支名称、标签名称或者commitid，如果不传则为默认分支。
    **取值范围：**
    字符串长度不少于1，不超过2000。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowFile/v4 --cli-profile=profileName --repository_id=1 --file_path=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    文件名称
  path
    string    文件路径
  size
    integer    文件大小
  encoding
    string    文件编码方式
  ref
    string    分支名称、tag名称或者commitid
  blob_id
    string    文件标识
  file_type
    string    文件类型
  commit.id
    string    id
  commit.message
    string    消息
  commit.parent_ids.[N]
    array<string>    父节点提交ID
  commit.authored_date
    string    创建该分支的时间
  commit.author_name
    string    创建者名称
  commit.author_email
    string    创建者邮箱
  commit.committed_date
    string    代码提交的日期和时间
  commit.committer_name
    string    提交者名称
  commit.committer_email
    string    提交者邮箱
  commit.open_gpg_verified
    boolean    是否打开gpg校验
  commit.verification_status
    integer    验证状态
  commit.gpg_primary_key_id
    string    GPG公钥的标识符
  commit.name
    string    用户名
  commit.gpg_nick_name
    string    昵称
  commit.gpg_tenant_name
    string    租户名
  commit.gpg_user_name
    string    特定GPG用户相关的信息
  content
    string    文件内容
  is_limited
    boolean    **参数解释：**
    文件是否受限。
    **取值范围：**
    - false, 不受限。
    - true, 受限。
  content_sha256
    string    sha256值
  last_commit_id
    string    最新提交commitid
  nick_name
    string    用户昵称
  tenant_name
    string    租户名称
  user_name
    string    用户名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "blob_id": "****",
  "commit": {
    "author_email": "liujian@example.com",
    "author_name": "CodeHub_beta_dev",
    "authored_date": "2025-01-14T02:56:17Z",
    "committed_date": "2025-01-14T02:56:17Z",
    "committer_email": "****",
    "committer_name": "****",
    "gpg_nick_name": null,
    "gpg_primary_key_id": null,
    "gpg_tenant_name": null,
    "gpg_user_name": null,
    "id": "****",
    "message": "****",
    "name": null,
    "open_gpg_verified": null,
    "parent_ids": [
      "****"
    ],
    "verification_status": null
  },
  "content": "****",
  "content_sha256": "****",
  "encoding": "base64",
  "file_type": "text/plain; charset=utf-8",
  "is_limited": false,
  "last_commit_id": "****",
  "name": "README.md",
  "nick_name": "****",
  "path": "README.md",
  "ref": "main",
  "size": 52,
  "tenant_name": "****",
  "user_name": "****"
}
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
