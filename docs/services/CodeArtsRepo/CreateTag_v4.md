# CreateTag

创建标签

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/repository/tags`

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
  --ref
    required    string    body    基于ref（分支、commitid）创建
  --tag_name
    required    string    body    新建标签名称
  --message
    optional    string    body    标签描述信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo CreateTag/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateTag/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "message": "string",
    "ref": "string",
    "tag_name": "string"
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo CreateTag/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  name
    string    标签名称
  message
    string    标签描述
  target
    string    基于commitid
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
  commit.short_id
    string    短id
  commit.created_at
    string    创建时间
  commit.title
    string    标题
  commit.author_avatar_url
    string    author_avatar_url
  commit.committer_avatar_url
    string    committer_avatar_url
  commit.relate_url.[N].related_id
    string    关联工作项ID
  commit.relate_url.[N].related_url
    string    关联工作URL
  commit.nick_name
    string    标题
  commit.tenant_name
    string    tenant_name
  commit.user_name
    string    用户名
  commit.author_id
    integer    作者id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "commit": {
    "author_avatar_url": "",
    "author_email": "****",
    "author_name": "****",
    "authored_date": "2025-02-21T03:33:04Z",
    "committed_date": "2025-02-21T03:33:04Z",
    "committer_avatar_url": "",
    "committer_email": "****",
    "committer_name": "****",
    "created_at": "2025-02-21T03:33:04Z",
    "id": "****",
    "message": "*****",
    "nick_name": "dev",
    "parent_ids": [
      "***"
    ],
    "short_id": "****",
    "tenant_name": "****",
    "title": "****",
    "user_name": "****"
  },
  "message": "",
  "name": "11123s4",
  "target": "a16f289be46*****0c4718c93ba18f478f8"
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
