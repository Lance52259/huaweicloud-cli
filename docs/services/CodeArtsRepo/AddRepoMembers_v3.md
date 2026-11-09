# AddRepoMembers

添加仓库成员。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v1/repositories/{{repository_uuid}}/members`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --repository_uuid
    required    string    path    仓库uuid(由CreateRepository接口返回)
  --users.[N].domain_id
    optional    string    body    用户的租户ID
  --users.[N].domain_name
    optional    string    body    用户的租户名称
  --users.[N].id
    optional    string    body    添加的用户ID
  --users.[N].name
    optional    string    body    添加的用户名
  --users.[N].role
    optional    integer    body    添加的用户权限，取值范围：20->浏览者，30->普通成员，40->管理员
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo AddRepoMembers/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo AddRepoMembers/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "users": [
      {
        "domain_id": "string",
        "domain_name": "string",
        "id": "string",
        "name": "string",
        "role": 0
      }
    ]
  },
  "path": {
    "repository_uuid": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo AddRepoMembers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result.[N].id
    string    用户id
  result.[N].message
    string    创建仓库成员信息
  result.[N].name
    string    用户名
  result.[N].status
    string    创建仓库成员状态
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "id": "87b3dc2019f04ee788cb635eb26154ca",
    "message": "add user success",
    "name": null,
    "status": "success"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
