# ListMergeRequestApprovers

获取合并请求审核人列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/approval-approvers`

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
  --source_branch
    required    string    query    **参数解释：**
    目标分支。创建MR时，变更代码所属的分支。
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
  --search
    optional    string    query    **参数解释：**
    查询关键字，可模糊匹配用户名称、用户昵称、租户名称。
  --target_repository_id
    optional    string    query    **参数解释：**
    目标仓库id。创建MR时，代码将要合入的仓库。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListMergeRequestApprovers/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeRequestApprovers/v4 --skeleton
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
    "search": "value",
    "source_branch": "value",
    "target_branch": "value",
    "target_repository_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListMergeRequestApprovers/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  required_approvers_list.[N]
    array<object>    **参数解释：**
    必选审核人列表。
    **取值范围：**
    不涉及。
  optional_approvers_list.[N]
    array<object>    **参数解释：**
    可选审核人列表。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "optional_approvers_list": [
      {
        "avatar_path": "",
        "avatar_url": "",
        "email": "",
        "error_message": "",
        "has_permission": true,
        "id": 9124,
        "name": "dev_test",
        "name_cn": "dev_test",
        "nick_name": "dev",
        "state": "active",
        "tenant_name": "test_tenant",
        "username": "c369c68f1ff84679b5a8ed904d8bff1c",
        "web_url": ""
      },
      {
        "avatar_path": "",
        "avatar_url": "",
        "email": "",
        "error_message": "",
        "has_permission": true,
        "id": 9125,
        "name": "dev_test1",
        "name_cn": "dev_test1",
        "nick_name": "dev1",
        "state": "active",
        "tenant_name": "test_tenant1",
        "username": "c369c68f1ff84679b5a8ed904d8bff11",
        "web_url": ""
      }
    ]
  },
  {
    "required_approvers_list": [
      {
        "avatar_path": "",
        "avatar_url": "",
        "email": "",
        "error_message": "",
        "has_permission": true,
        "id": 9126,
        "name": "dev_test2",
        "name_cn": "dev_test2",
        "nick_name": "dev2",
        "state": "active",
        "tenant_name": "test_tenant2",
        "username": "c369c68f1ff84679b5a8ed904d8bff12",
        "web_url": ""
      },
      {
        "avatar_path": "",
        "avatar_url": "",
        "email": "",
        "error_message": "",
        "has_permission": true,
        "id": 9127,
        "name": "dev_test3",
        "name_cn": "dev_test3",
        "nick_name": "dev3",
        "state": "active",
        "tenant_name": "test_tenant3",
        "username": "c369c68f1ff84679b5a8ed904d8bff13",
        "web_url": ""
      }
    ]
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
