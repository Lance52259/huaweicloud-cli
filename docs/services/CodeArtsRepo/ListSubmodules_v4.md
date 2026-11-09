# ListSubmodules

获取仓库指定分支或者标签子模块列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/submodules`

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
  --sha
    required    string    query    **参数解释：**
    分支名、tag名、提交ID。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListSubmodules/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListSubmodules/v4 --skeleton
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
    "sha": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListSubmodules/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].repo_id
    integer    **参数解释：**
    仓库ID。
  [N].branch
    string    **参数解释：**
    分支名。
    **取值范围：**
    最小1个字节，最大200字节。
  [N].path
    string    **参数解释：**
    分支名。
    **取值范围：**
    最小1个字节，最大200字节
  [N].git_url
    string    **参数解释：**
    子模块Git地址。
  [N].submodule_branch
    string    **参数解释：**
    子模块分支名。
    **取值范围：**
    最小1个字节，最大200字节。
  [N].namespace_uuid
    string    组织名/组织名.../仓库名
  [N].submodule_repo_id
    integer    **参数解释：**
    子模块仓库ID。
  [N].repo_name
    string    **参数解释：**
    子模块仓库名称。
  [N].sub_commitId
    string    **参数解释：**
    子模块仓库提交。
  [N].deployKey_status
    integer    **参数解释：**
    部署密钥同步状态。
    **取值范围：**
    - 0，不同步。
    - 1，同步。
  [N].status
    integer    **参数解释：**
    子模块状态。
    **取值范围：**
    - 0，异常。
    - 1，正常。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "branch": "base64",
    "deployKey_status": 0,
    "git_url": "git@.**.***example.com:12345/repo1122.git",
    "namespace_uuid": "0379d2da2bae4c38b3d2fbbdb6asd2fs",
    "path": "repo1122",
    "repo_id": 2112016472,
    "repo_name": "repo1122",
    "status": 1,
    "sub_commitId": "7963ac02",
    "submodule_branch": "dsds",
    "submodule_repo_id": 2112000256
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
