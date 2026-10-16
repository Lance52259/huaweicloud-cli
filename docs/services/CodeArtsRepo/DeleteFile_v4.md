# DeleteFile

删除文件

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`DELETE /v4/repositories/{{repository_id}}/repository/file`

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
  --branch
    required    string    query    **参数解释：**
    分支名称。
    **取值范围：**
    字符串长度不少于1，不超过2000。
  --commit_message
    required    string    query    **参数解释：**
    删除描述。
    **取值范围：**
    字符串长度不少于1，不超过2000。
  --file_path
    required    string    query    **参数解释：**
    文件路径。
    **取值范围：**
    字符串长度不少于1，不超过10000。
  --author_email
    optional    string    query    **参数解释：**
    作者邮箱。
    **取值范围：**
    字符串长度不少于1，不超过2000。
  --author_name
    optional    string    query    **参数解释：**
    作者名称
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo DeleteFile/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo DeleteFile/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "author_email": "value",
    "author_name": "value",
    "branch": "value",
    "commit_message": "value",
    "file_path": "value"
  }
}
```

```bash
hcloud CodeArtsRepo DeleteFile/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 204）

```json
{
  "status": "success"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
