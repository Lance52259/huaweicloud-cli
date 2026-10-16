# ListRepositoryContributors

获取仓库贡献者列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/contributors`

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
  --author
    optional    string    query    **参数解释：**
    提交者。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --order_by
    optional    string    query    **参数解释：**
    排序方式。
    **取值范围：**
    - name，名字。
    - email，邮箱。
    - commits，提交数量。
  --ref_name
    optional    string    query    **参数解释：**
    分支或者tag名称。
    **约束限制：**
    不支持以 - . refs/heads/ refs/remotes/ 开头，不支持空格 [ \ < ~ ^ : ? * ! ( ) ' " | 等特殊字符，不支持以. / .lock结尾。
    **取值范围：**
    字符串长度不少于1，不超过200。
    **默认取值：**
    仓库默认分支。
  --skip_merge
    optional    boolean    query    **参数解释：**
    是否跳过合并。
    **约束限制：**
    不涉及。
    **取值范围：**
    - false, 跳过合并
    - true, 不跳过合并
  --sort
    optional    string    query    **参数解释：**
    返回排序
    - asc 按提交数量正序返回
    - desc 按提交数量倒序返回
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListRepositoryContributors/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryContributors/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "author": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "ref_name": "value",
    "skip_merge": true,
    "sort": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListRepositoryContributors/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
    "commits": 4,
    "email": "aaaa@example.com",
    "name": "abc",
    "nick_name": null,
    "tenant_name": "adc",
    "user_name": "sda"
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
