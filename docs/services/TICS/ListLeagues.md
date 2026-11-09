# ListLeagues

功能描述：用户可以使用该接口获取联盟列表。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/league-info`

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
  --type
    required    string    query    查询的联盟类型，owned:创建者，participativenormal:参与者
```

## 请求示例

```bash
hcloud TICS ListLeagues --cli-profile=profileName --project_id=value --limit=1 --offset=1 --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  lists.[N].bcs_channel_name
    string    BCS通道名称
  lists.[N].bcs_ip
    string    BCS浏览器ip
  lists.[N].bcs_org_name
    string    BCS组织名称
  lists.[N].block_chain_id
    string    BCS服务实例ID
  lists.[N].block_chain_name
    string    BCS服务实例名称
  lists.[N].create_date
    string    创建日期
  lists.[N].create_time
    integer    创建时间
  lists.[N].creator_id
    string    创建人id
  lists.[N].creator_name
    string    创建人名称
  lists.[N].expire_time
    integer    过期时间
  lists.[N].id
    string    联盟id
  lists.[N].league_status
    string    联盟状态,CREATING.创建中,CREATE_FAILED.创建失败,NORMAL.正常,UPDATING.升级中,UPDATE_FAILED.升级失败,ROLLING.回滚中,ROLL_FAILED.回滚失败,DELETING.删除中,DELETE_FAILED.删除失败,DELETED.已删除
  lists.[N].name
    string    联盟名称
  lists.[N].partners
    integer    联盟成员数
  lists.[N].type
    string    参与类型,OWNER.所有者,PARTNER.参与者
  lists.[N].version
    string    联盟版本
  total
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lists": [
    {
      "create_date": "2022-10-08T07:45:03.413+00:00",
      "create_time": 1665215103413,
      "creator_id": "098593b08f00d2a34f64c004408b64bc",
      "creator_name": "user01",
      "expire_time": 0,
      "id": "ef73b252a0ad4b5db21a12c40a413b2f",
      "league_status": "NORMAL",
      "name": "test",
      "partners": 3,
      "type": "OWNER",
      "version": "1.15.1"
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
