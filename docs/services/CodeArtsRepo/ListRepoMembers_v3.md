# ListRepoMembers

获取仓库成员列表,可通过关键字搜索某成员。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v1/repositories/{{repository_uuid}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_uuid
    required    string    path    仓库uuid(由CreateRepository接口返回)
  --page_index
    optional    integer    query    第几页
  --page_size
    optional    integer    query    每页显示size
  --subject
    optional    string    query    搜索关键字
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListRepoMembers/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepoMembers/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_uuid": "value"
  },
  "query": {
    "page_index": 1,
    "page_size": 1,
    "subject": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListRepoMembers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result.total
    integer    仓库成员总数
  result.users.[N].description
    string    仓库成员描述
  result.users.[N].domain_id
    string    租户id
  result.users.[N].domain_name
    string    租户名
  result.users.[N].email
    string    邮箱地址
  result.users.[N].enabled
    string    成员是否可用
  result.users.[N].name
    string    用户名
  result.users.[N].role
    integer    仓库用户权限，取值范围：30->普通成员，40->管理员
  result.users.[N].user_id
    string    用户id
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "total": 2,
    "users": [
      {
        "description": null,
        "domain_id": "159b65b41ead484d8ddff250a4731781",
        "domain_name": "repo",
        "email": null,
        "enabled": null,
        "name": "repo",
        "role": 40,
        "user_id": "5836"
      },
      {
        "description": null,
        "domain_id": "159b65b41ead484d8ddff250a4731781",
        "domain_name": "repo",
        "email": null,
        "enabled": null,
        "name": "repo",
        "role": 30,
        "user_id": "6057"
      }
    ]
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
