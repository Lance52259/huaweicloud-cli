# ListPartners

功能描述：用户可以使用该接口获取联盟组员信息

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/partners`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --league_id
    required    string    path    联盟id，最大32位，字母和数字组成
  --limit
    required    integer    query    每页记录数，取值0-100
  --offset
    required    integer    query    记录数偏移量
```

## 请求示例

```bash
hcloud TICS ListPartners --cli-profile=profileName --project_id=value --league_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  lists.[N].id
    string    联盟合作方Id
  lists.[N].partner_domain_alias
    string    联盟合作方别名
  lists.[N].partner_domain_name
    string    联盟合作方租户名
  lists.[N].partner_status
    string    联盟合作方状态
  total
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lists": [
    {
      "id": "8e06e2722ef54f67a8b42e9609f3cf04",
      "partner_domain_alias": "dayu003",
      "partner_domain_name": "user1",
      "partner_status": "JOINED"
    },
    {
      "id": "2820810528fc4f1ba7eda2ae2de0a119",
      "partner_domain_alias": "tics02",
      "partner_domain_name": "user2",
      "partner_status": "JOINED"
    },
    {
      "id": "351bbd7f60e54c9d93d1a4e0b1a099bc",
      "partner_domain_alias": "league_creator",
      "partner_domain_name": "user2",
      "partner_status": "JOINED"
    }
  ],
  "total": 3
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
