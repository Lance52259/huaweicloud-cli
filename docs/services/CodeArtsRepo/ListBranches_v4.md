# ListBranches

获取分支列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/branches`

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
  --branch_type
    optional    string    query    **参数解释：**
    分支类型，默认返回全部分支，not_protect，返回非保护分支。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  --creator
    optional    string    query    **参数解释：**
    创建者，用户ID或者IamId。
    **取值范围：**
    字符串长度不少于1，不超过100000。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --query_view
    optional    string    query    **参数解释：**
    分支类型
    **约束限制：**
    - my_branches，个人分支。
    - active，活跃分支。
    - stale，过时分支。
    - all_branches，所有分支。
  --sort
    optional    string    query    **参数解释：**
    排序方式
    **约束限制：**
    - name，分支名倒序。
    - updated_desc，更新时间倒序。
    - updated_asc，更新时间正序。
  --view
    optional    string    query    **参数解释：**
    结果集属性，根据给定的参数返回不同的结果
    **约束限制：**
    - all，返回分支的所有信息。
    - basic，返回分支的基本信息。
    - simple，返回分支的简单信息。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListBranches/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListBranches/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "branch_type": "value",
    "creator": "value",
    "limit": 1,
    "offset": 1,
    "query_view": "value",
    "sort": "value",
    "view": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListBranches/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
    "can_delete": null,
    "can_download": null,
    "can_push": null,
    "can_read": null,
    "default": true,
    "name": "master"
  }
]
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
