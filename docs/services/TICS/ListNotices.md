# ListNotices

功能描述：用户可以使用该接口查询通知管理列表。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/notices`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构

成功响应（HTTP 200）字段：

```text
  lists.[N].create_time
    string    创建时间
  lists.[N].creator_id
    string    创建者Id
  lists.[N].creator_name
    string    创建者名称
  lists.[N].domain_alias
    string    租户别名
  lists.[N].domain_name
    string    租户名称
  lists.[N].league.bcs_channel_name
    string    BCS通道名称
  lists.[N].league.bcs_ip
    string    BCS浏览器ip
  lists.[N].league.bcs_org_name
    string    BCS组织名称
  lists.[N].league.block_chain_id
    string    BCS服务实例ID
  lists.[N].league.block_chain_name
    string    BCS服务实例名称
  lists.[N].league.create_time
    integer    创建时间
  lists.[N].league.creator_name
    string    创建人名称
  lists.[N].league.description
    string    描述信息
  lists.[N].league.expire_time
    integer    过期时间
  lists.[N].league.id
    string    联盟id
  lists.[N].league.name
    string    联盟名称
  lists.[N].league.partners
    integer    联盟成员数
  lists.[N].league_id
    string    联盟Id
  lists.[N].league_name
    string    联盟名称
  lists.[N].partner_id
    string    联盟参与方Id
  lists.[N].partner_status
    string    联盟参与方状态，JOINED.已加入，JOIN_PENDING_APPROVAL.待审核，JOIN_REJECTED.拒绝加入，QUIT.已退出
  lists.[N].partners.[N].id
    string    联盟合作方Id
  lists.[N].partners.[N].partner_domain_alias
    string    联盟合作方别名
  lists.[N].partners.[N].partner_domain_name
    string    联盟合作方租户名
  lists.[N].partners.[N].partner_status
    string    联盟合作方状态
  lists.[N].update_id
    string    更新者Id
  lists.[N].update_name
    string    更新者名称
  lists.[N].update_time
    string    更新时间
  total
    integer    总记录数
```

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
