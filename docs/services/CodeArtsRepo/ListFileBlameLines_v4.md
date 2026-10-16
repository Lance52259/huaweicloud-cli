# ListFileBlameLines

获取文件追溯信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/blame`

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
