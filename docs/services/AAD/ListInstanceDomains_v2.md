# ListInstanceDomains

查询实例关联的域名信息

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/instances/{{instance_id}}/domains`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    实例id
  --limit
    optional    integer    query    限制条数
  --offset
    optional    integer    query    偏移量
```

## 请求示例

```bash
hcloud AAD ListInstanceDomains/v2 --cli-profile=profileName --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例id
  instance_name
    string    实例名称
  domains.[N].domain_id
    string    域名ID
  domains.[N].domain_name
    string    域名
  domains.[N].cname
    string    域名cname
  domains.[N].domain_status
    string    域名状态 NORMAL = '0', FREEZE = '1'
  domains.[N].cc_status
    integer    cc防护状态
  domains.[N].https_cert_status
    integer    证书状态：1---已上传  2---未上传
  domains.[N].cert_name
    string    证书名称
  domains.[N].protocol_type.[N]
    array<string>    域名协议
  domains.[N].real_server_type
    integer    源站类型
  domains.[N].real_servers
    string    源站
  domains.[N].waf_status
    integer    waf防护状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domains": [
    {
      "cc_status": 0,
      "cert_name": "string",
      "cname": "string",
      "domain_id": "string",
      "domain_name": "string",
      "domain_status": "string",
      "https_cert_status": 0,
      "protocol_type": [
        "string"
      ],
      "real_server_type": 0,
      "real_servers": "string",
      "waf_status": 0
    }
  ],
  "instance_id": "333b8ac5-bfff-44de-ba24-6b3f4f12108660473432be20",
  "instance_name": "CAD_instance"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
