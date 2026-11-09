# ListMergeRequestEvaluations

获取合并请求评价列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/evaluations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --merge_request_iid
    required    integer    path    **参数解释：**
     合并请求 iid。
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListMergeRequestEvaluations/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeRequestEvaluations/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListMergeRequestEvaluations/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    评价id。
  merge_request_id
    integer    **参数解释：**
    合并请求id。
  level
    integer    **参数解释：**
    分数。
  created_at
    string    **参数解释：**
    创建时间。
  updated_at
    string    **参数解释：**
    更新时间。
  content
    string    **参数解释：**
    评价文本内容。
  user.id
    integer    **参数解释：**
    用户id。
  user.name
    string    **参数解释：**
    用户名称。
  user.username
    string    **参数解释：**
    用户名。
  user.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  user.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  user.avatar_url
    string    用户头像url
  user.avatar_path
    string    用户头像路径
  user.email
    string    用户邮箱
  user.name_cn
    string    用户中文名称
  user.web_url
    string    用户个人首页
  user.nick_name
    string    用户昵称
  user.tenant_name
    string    租户名称
  user.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  custom_evaluations.[N].id
    integer    **参数解释：**
    自定义评价id。
  custom_evaluations.[N].evaluation_type_id
    integer    评价类型id
  custom_evaluations.[N].level
    integer    评价等级
  custom_evaluations.[N].name
    string    评价名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "content": 1,
    "created_at": "2025-08-07T14:29:41+08:00",
    "custom_evaluations": [
      {
        "evaluation_type_id": 4299,
        "id": 5331,
        "level": 4,
        "name": "代码逻辑是否清晰"
      },
      {
        "evaluation_type_id": 4297,
        "id": 5332,
        "level": 5,
        "name": "代码量是否适中"
      }
    ],
    "id": 5336,
    "level": 5,
    "merge_request_id": 76882,
    "updated_at": "2025-08-07T14:29:41+08:00",
    "user": {
      "avatar_url": null,
      "email": "4396e7d959da4095b30cac0f0b45e6f6@example.com",
      "id": 9443,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "example_name",
      "state": "active",
      "tenant_name": "example_name",
      "username": "4396e7d959da4095b30cac0f0b45e6f6",
      "web_url": "https://example.com/4396e7d959da4095b30cac0f0b45e6f6"
    }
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
