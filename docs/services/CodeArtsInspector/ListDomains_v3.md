# ListDomains

获取租户的所有网站资产

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/webscan/domains`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auth_status
    optional    string    query    网站域名的认证状态:
      * unauth - 未认证
      * auth - 已认证
      * invalid - 认证文件无效
      * manual - 人工认证
      * skip - 免认证
  --domain_id
    optional    string    query    网站域名ID
  --limit
    optional    integer    query    分页查询，每页显示的条目数量
  --offset
    optional    integer    query    分页查询，偏移量，表示从此偏移量开始查询
```

## 请求示例

1. 执行 `hcloud CodeArtsInspector ListDomains/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsInspector ListDomains/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "auth_status": "value",
    "domain_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CodeArtsInspector ListDomains/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    网站域名总数
  top_level_domain_num
    integer    网站一级域名总数
  domains.[N]
    array<string>    网站域名列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domains": [
    {
      "alias": "网站资产1",
      "auth_status": "auth",
      "create_time": "2021-09-18 16:26:24",
      "domain_id": "2ec0993b8572455aacf14b6f9288b167",
      "domain_name": "127.0.0.1:8080",
      "high": 0,
      "hint": 2,
      "low": 0,
      "middle": 1,
      "protocol_type": "https://",
      "top_level_domain_id": "e38db200a348414f9c8df6418dab0765"
    }
  ],
  "top_level_domain_num": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
