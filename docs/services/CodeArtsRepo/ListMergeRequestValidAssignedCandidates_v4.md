# ListMergeRequestValidAssignedCandidates

获取仓库审核人或合并人

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/assignee-candidates`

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
  --target_branch
    required    string    query    **参数解释：**
    目标分支。创建MR时，代码将要合入的分支。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --merge_request_iid
    optional    integer    query    **参数解释：**
     合并请求 iid。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --only_developers
    optional    boolean    query    **参数解释：**
    true: 仅返回开发者。
  --search
    optional    string    query    **参数解释：**
    查询关键字，可模糊匹配用户名称、用户昵称、租户名称。
  --search_by_name_list
    optional    string    query    **参数解释：**
    批量匹配用户，一次可传多个用户的用户名和昵称，用", "分隔，最多50个。示例："zhangsan, lisi, wangwu"
  --target_repository_id
    optional    string    query    **参数解释：**
    目标仓库id。创建MR时，代码将要合入的仓库。
  --view
    optional    string    query    **参数解释：**
    approver: 获取审核人
    assingee: 获取合并人
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListMergeRequestValidAssignedCandidates/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeRequestValidAssignedCandidates/v4 --skeleton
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
    "merge_request_iid": 1,
    "offset": 1,
    "only_developers": true,
    "search": "value",
    "search_by_name_list": "value",
    "target_branch": "value",
    "target_repository_id": "value",
    "view": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListMergeRequestValidAssignedCandidates/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N]
    array<object>    **参数解释：**
    合并请求检视用户详细信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "avatar_path": null,
    "email": "0e87c9d84a7f49e786f9ee4bfaaf1b0f@example.com",
    "error_message": null,
    "has_permission": true,
    "id": 23559,
    "is_committer": false,
    "is_verified": false,
    "name": "example_name/deploy_admin_trust",
    "name_cn": "example_name/deploy_admin_trust",
    "nick_name": null,
    "service_license_status": 1,
    "state": "active",
    "tenant_name": "example_name",
    "username": "0e87c9d84a7f49e786f9ee4bfaaf1b0f",
    "web_url": "https://example.com/0e87c9d84a7f49e786f9ee4bfaaf1b0f"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
