# KeystoneListProtocols

该接口可以用于查询协议列表。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/OS-FEDERATION/identity_providers/{{idp_id}}/protocols`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --idp_id
    required    string    path    身份提供商ID。
```

## 请求示例

```bash
hcloud IAM KeystoneListProtocols/v3 --cli-profile=profileName --idp_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  links.self
    string    资源链接地址。
  links.previous
    string    前一邻接资源链接地址。
  links.next
    string    后一邻接资源链接地址。
  protocols.[N].id
    string    协议ID。
  protocols.[N].mapping_id
    string    映射ID。
  protocols.[N].links.identity_provider
    string    身份提供商的资源链接地址。
  protocols.[N].links.self
    string    资源链接地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/protocols"
  },
  "protocols": [
    {
      "id": "saml",
      "links": {
        "identity_provider": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/identity_providers/ACME",
        "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/identity_providers/ACME/protocols/saml"
      },
      "mapping_id": "ACME"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
