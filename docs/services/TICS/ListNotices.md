# ListNotices

功能描述：用户可以使用该接口查询通知管理列表。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/notices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页记录数，取值0-100
  --offset
    required    integer    query    记录数偏移量
```

## 请求示例

```bash
hcloud TICS ListNotices --cli-profile=profileName --project_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lists": [
    {
      "create_time": "2022-10-08T08:00:55.000+00:00",
      "creator_id": "098593b08f00d2a34f64c004408b64bc",
      "creator_name": "user01",
      "domain_alias": "league_creator",
      "domain_name": "user01",
      "league": {
        "create_time": 0,
        "creator_name": "user01",
        "expire_time": 0,
        "id": "ef73b252a0ad4b5db21a12c40a413b2f",
        "name": "1.14.1升级验证",
        "partners": 0
      },
      "league_id": "ef73b252a0ad4b5db21a12c40a413b2f",
      "league_name": "1.14.1升级验证",
      "partner_id": "098593b06a80d2a30f5fc004c28f6da0",
      "partner_status": "JOINED",
      "partners": [
        {
          "id": "2820810528fc4f1ba7eda2ae2de0a119",
          "partner_domain_alias": "tics02",
          "partner_domain_name": "user02",
          "partner_status": "JOINED"
        },
        {
          "id": "351bbd7f60e54c9d93d1a4e0b1a099bc",
          "partner_domain_alias": "league_creator",
          "partner_domain_name": "user01",
          "partner_status": "JOINED"
        },
        {
          "id": "8e06e2722ef54f67a8b42e9609f3cf04",
          "partner_domain_alias": "dayu003",
          "partner_domain_name": "user03",
          "partner_status": "JOINED"
        }
      ],
      "update_name": "user01",
      "update_time": "2022-10-08T08:00:55.000+00:00"
    }
  ],
  "total": 1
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
