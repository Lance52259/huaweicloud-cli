# AssociateGroupUserGroup

关联代码组与成员组

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/{{project_id}}/groups/{{group_id}}/user-group/{{user_group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    integer    path    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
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
hcloud CodeArtsRepo AssociateGroupUserGroup/v4 --cli-profile=profileName --project_id=value --group_id=1 --user_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  success.[N].id
    string    用户id
  success.[N].iam_id
    string    iam_id
  success.[N].name
    string    成员名字
  failure.[N].iam_id
    string    iam_id
  failure.[N].message.[N]
    array<string>    失败原因
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "failure": [],
  "success": [
    {
      "iam_id": "4a7049ad346d43419328a37b93b38ad4",
      "id": 10091,
      "name": "paas_codeartsrepo_f30041672_01"
    },
    {
      "iam_id": "4a7049ad346d43419328a37b93b38ad4",
      "id": 9443,
      "name": "example_name"
    },
    {
      "iam_id": "4a7049ad346d43419328a37b93b38ad4",
      "id": 9405,
      "name": "example_name"
    }
  ]
}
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
