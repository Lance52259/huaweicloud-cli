# AddRepositoryMembers

批量添加仓库成员

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/members`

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

1. 执行 `hcloud CodeArtsRepo AddRepositoryMembers/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo AddRepositoryMembers/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "users": [
      {
        "repository_role_Id": "value",
        "tenant_id": "value",
        "tenant_name": "value",
        "user_iam_id": "value",
        "user_name": "value"
      }
    ]
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo AddRepositoryMembers/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
