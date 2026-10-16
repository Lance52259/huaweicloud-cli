# ListEnterpriseOrganizations

企业主账号在自建平台查询企业组织结构。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/enterprises/multi-accounts/enterprise-organizations`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --parent_id
    optional    string    query    指定的节点ID。为空则从根节点查起。此参数不携带或携带值为空时，不作为筛选条件。 说明： 此参数须由纯数字组成。
  --recursive_query
    optional    integer    query    是否递归查询。0：不递归（默认）1：递归如果不递归，只返回起始节点的直接子节点。此参数不携带或携带值为空时，不作为筛选条件。
```

## 请求示例

```bash
hcloud BSS ListEnterpriseOrganizations --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  root_id
    string    根节点ID，如果请求有parent_id，则该参数无值。
  root_name
    string    根节点名称，如果请求有parent_id，则该参数无值。  说明： 组织根节点没有设置组织名称时，可能为空。
  child_nodes.[N].relation_id
    string    实体关系ID。
  child_nodes.[N].id
    string    节点ID（即组织单元的Party ID）。
  child_nodes.[N].name
    string    节点名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "child_nodes": [
    {
      "child_nodes": [],
      "id": "933",
      "name": "组织",
      "relation_id": "849"
    },
    {
      "child_nodes": [
        {
          "child_nodes": [],
          "id": "818",
          "name": "组织2",
          "relation_id": "735"
        },
        {
          "child_nodes": [],
          "id": "819",
          "name": "组织3",
          "relation_id": "736"
        },
        {
          "child_nodes": [],
          "id": "823",
          "name": "组织4",
          "relation_id": "740"
        },
        {
          "child_nodes": [],
          "id": "824",
          "name": "组织5",
          "relation_id": "741"
        }
      ],
      "id": "817",
      "name": "组织1",
      "relation_id": "734"
    }
  ],
  "root_id": null,
  "root_name": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
