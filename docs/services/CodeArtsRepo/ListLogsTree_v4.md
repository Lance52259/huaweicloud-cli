# ListLogsTree

查看文件树

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/logs-tree`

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
  --ref
    optional    string    query    **参数解释：**
    引用，可以是分支名称、标签名称或者commitid，如果不传则为默认分支。
    **取值范围：**
    字符串长度不少于1，不超过2000。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListLogsTree/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListLogsTree/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "ref": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListLogsTree/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].name
    string    **参数解释：**
    文件名
  [N].path
    string    **参数解释：**
    路径
  [N].type
    string    **参数解释：**
    文件类型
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
  [N].blob_id
    string    **参数解释：**
    文件id
  [N].submodule_url
    string    **参数解释：**
    子模块url地址
  [N].is_limited
    boolean    **参数解释：**
    文件是否受限
  [N].submodule_link
    string    **参数解释：**
    子模块链接
  [N].md5
    string    **参数解释：**
    文件md5
  [N].nick_name
    string    **参数解释：**
    最近提交作者昵称
  [N].tenant_name
    string    **参数解释：**
    租户名称
  [N].user_name
    string    **参数解释：**
    用户名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "blob_id": "****",
    "commit": {
      "author_email": "aan@example.com",
      "author_name": "****",
      "authored_date": "2024-10-29T03:02:10Z",
      "committed_date": "2024-10-29T03:02:10Z",
      "committer_email": "aa@example.com",
      "committer_name": "****",
      "gpg_nick_name": null,
      "gpg_primary_key_id": null,
      "gpg_tenant_name": null,
      "gpg_user_name": null,
      "id": "188680745edb3955***a6f9b110019c145955",
      "message": "rr",
      "name": null,
      "open_gpg_verified": null,
      "parent_ids": [
        "456ac4f94816****deec9a95a2faf33f199fc"
      ],
      "verification_status": null
    },
    "is_limited": false,
    "md5": "****",
    "name": "eer",
    "nick_name": "****",
    "path": "eer",
    "submodule_link": null,
    "submodule_url": null,
    "tenant_name": "****",
    "type": "tree",
    "user_name": "****"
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
