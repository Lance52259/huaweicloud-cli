# AddRepositoryMembers

批量添加仓库成员

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/members`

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
  --users.[N].repository_role_Id
    optional    string    body    **参数解释：**
    角色id。
    **约束限制：**
    - 不涉及。
  --users.[N].tenant_id
    optional    string    body    **参数解释：**
    租户id。
    **约束限制：**
    - 不涉及。
  --users.[N].tenant_name
    optional    string    body    **参数解释：**
    租户名称。
    **约束限制：**
    - 不涉及。
  --users.[N].user_iam_id
    optional    string    body    **参数解释：**
    用户iamId
    **约束限制：**
    不涉及。
  --users.[N].user_name
    optional    string    body    **参数解释：**
    用户名称。
    **约束限制：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo AddRepositoryMembers/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo AddRepositoryMembers/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "users": [
      {
        "repository_role_Id": "string",
        "tenant_id": "string",
        "tenant_name": "string",
        "user_iam_id": "string",
        "user_name": "string"
      }
    ]
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo AddRepositoryMembers/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].status
    string    **参数解释：**
    批量添加是否成功
    **约束限制：**
    - success，全部添加成功。
    - error，未全部添加成功。
  [N].result.[N].user_iam_id
    string    **参数解释：**
    用户iamId
    **约束限制：**
    不涉及。
  [N].result.[N].user_name
    string    **参数解释：**
    用户名称。
    **约束限制：**
    不涉及。
  [N].result.[N].tenant_name
    string    **参数解释：**
    租户名称。
    **约束限制：**
    - 不涉及。
  [N].result.[N].user_nick_name
    string    **参数解释：**
    用户昵称。
    **约束限制：**
    - 不涉及。
  [N].result.[N].status
    string    **参数解释：**
    角色id。
    **约束限制：**
    **约束限制：**
    - success，添加成功。
    - error，添加失败。
  [N].result.[N].message
    string    **参数解释：**
    成员添加结果信息。
    **约束限制：**
    - 不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "message": "添加成员成功",
      "status": "success",
      "tenant_name": "tenant_example",
      "user_iam_id": "9ce763c569e54df38804944fe597ba72",
      "user_name": "test_name",
      "user_nick_name": "nicekName"
    }
  ],
  "status": "success"
}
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
