# ListAccountAgencies

列出账号分配给用户的所有委托或信任委托

- 云服务：IdentityCenterPortalAPI（IdentityCenterPortalAPI）
- 接口版本：v1
- 请求方式：`GET /v1/assigned-agencies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --access-token
    required    string    header    创建令牌接口调用签发的访问令牌
  --account_id
    required    string    query    帐户的全局唯一标识符（ID）
  --limit
    optional    integer    query    页面中最大结果数量。
  --marker
    optional    string    query    分页标记。非分页的接口，不使用该值。
```

## 请求示例

1. 执行 `hcloud IdentityCenterPortalAPI ListAccountAgencies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterPortalAPI ListAccountAgencies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "account_id": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud IdentityCenterPortalAPI ListAccountAgencies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_list": [
    {
      "account_id": "5146d03d8aaaaaaaaaaaabbae60620a5",
      "agency_name": "example-agency-name",
      "agency_urn": "example-agency-urn",
      "description": "example agency",
      "permission_set_name": "example-permission-set-name"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
