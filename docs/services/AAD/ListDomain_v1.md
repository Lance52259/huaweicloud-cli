# ListDomain

查询域名列表

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/aad/protected-domains`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    限制条数
  --offset
    optional    integer    query    偏移量
```

## 请求示例

```bash
hcloud AAD ListDomain/v1 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    域名总数
  items.[N].domain_id
    string    域名ID
  items.[N].domain_name
    string    域名
  items.[N].cname
    string    域名cname
  items.[N].protocol.[N]
    array<string>    域名协议
  items.[N].real_server_type
    integer    源站类型
  items.[N].real_servers
    string    源站
  items.[N].waf_status
    integer    waf防护状态
  items.[N].enterprise_project_id
    string    企业项目ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "items": [
    {
      "cname": "8bacXXXX73fd.huaweisafedns.cn",
      "domain_id": "0d3eXXXX6c42",
      "domain_name": "www.test2.com",
      "enterprise_project_id": "0",
      "protocol": [
        "HTTP"
      ],
      "real_server_type": 1,
      "real_servers": "*.test2.com",
      "waf_status": 1
    },
    {
      "cname": "1604XXXXc833.huaweisafedns.cn",
      "domain_id": "a115XXXXfafe",
      "domain_name": "test1.com",
      "enterprise_project_id": "51bcXXXX-XXXX-XXXX-XXXX-XXXXa06b",
      "protocol": [
        "HTTPS",
        "HTTP"
      ],
      "real_server_type": 1,
      "real_servers": "test1.com",
      "waf_status": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
