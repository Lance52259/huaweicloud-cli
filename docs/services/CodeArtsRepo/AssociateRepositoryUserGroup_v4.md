# AssociateRepositoryUserGroup

关联仓库与成员组

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/{{project_id}}/repositories/{{repository_id}}/user-group/{{user_group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --user_group_id
    required    string    path    **参数解释：**
    成员组id。
    **取值范围：**
    字符串长度32。
```

## 请求示例

```bash
hcloud CodeArtsRepo AssociateRepositoryUserGroup/v4 --cli-profile=profileName --project_id=value --repository_id=1 --user_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释：**
    关联结果。
    **取值范围：**
    - success，关联成功。
    - error,关联失败。
```

## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "CH_23_51308",
  "error_msg": "成员组已经被添加"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
