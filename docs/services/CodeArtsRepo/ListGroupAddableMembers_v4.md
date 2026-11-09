# ListGroupAddableMembers

获取代码组下可添加的成员列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/members/addable-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    integer    path    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
    **默认取值：**
    不涉及。
  --project_id
    required    string    query    **参数解释：**
    项目的32位uuid，项目唯一标识，通过[[查询项目列表](https://support.huaweicloud.com/api-projectman/ListProjectsV4.html)](tag:hws)[[查询项目列表](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[查询项目列表](https://support.huaweicloud.com/intl/zh-cn/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[查询项目列表](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **取值范围：**
    字符串长度32。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --search
    optional    string    query    **参数解释：**
    检索内容
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListGroupAddableMembers/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListGroupAddableMembers/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "group_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "project_id": "value",
    "search": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListGroupAddableMembers/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].iam_id
    string    **参数解释：**
    用户iam_id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].user_id
    string    **参数解释：**
    用户userId。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].name
    string    **参数解释：**
    用户名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].nick_name
    string    **参数解释：**
    用户昵称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].domain_name
    string    **参数解释：**
    租户名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].domain_id
    string    **参数解释：**
    租户id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].repo_role_id
    string    **参数解释：**
    角色id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].req_role_id
    string    **参数解释：**
    项目角色id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].repo_role_name
    string    **参数解释：**
    角色名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].req_role_name
    string    **参数解释：**
    项目角色名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "domain_id": "159b65b41ead484d8ddff250a4731781",
    "domain_name": "devcloud_codehub_l00314597_01",
    "iam_id": "7be75ff77809436bb8acb031a7640098",
    "name": "7be75ff77809436bb8acb031a7640098",
    "nick_name": null,
    "repo_role_id": "c58e56f8e8684d2e83f48b8674485de7",
    "repo_role_name": "Committer",
    "req_role_id": "c58e56f8e8684d2e83f48b8674485de7",
    "req_role_name": "Committer",
    "user_id": null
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
