# CheckTokenVerification

校验token是否可访问当前环境

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/users/token-verification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud eiHealth CheckTokenVerification/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  expires_time
    string    过期时间
  project.id
    string    项目id
  project.name
    string    项目名
  roles.[N].id
    string    角色id
  roles.[N].name
    string    角色名
  user.domain.id
    string    账号id
  user.domain.name
    string    账号名
  user.id
    string    用户id
  user.name
    string    用户名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "expires_time": "2022-09-02T10:08:57.686+00:00",
  "project": {
    "id": "06f1c15e6f0010672f86c00300...",
    "name": "project-example-01"
  },
  "roles": [
    {
      "id": "19bb93eec4ca4f08aefdc02da76d8f3c",
      "name": "readonly"
    }
  ],
  "user": {
    "domain": {
      "id": "d78cbac186b744899480f25bd022f...",
      "name": "IAMDomain"
    },
    "id": "086ba757f90089cf0fe5c000dbe7f...",
    "name": "user-example"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
