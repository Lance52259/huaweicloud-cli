# DisassociateCertificate

如果域名证书不再需要或者已过期，则可以删除证书内容。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`DELETE /v1.0/apigw/api-groups/{{group_id}}/domains/{{domain_id}}/certificate/{{certificate_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --certificate_id
    required    string    path    证书的编号
  --domain_id
    required    string    path    域名的编号
  --group_id
    required    string    path    分组的编号
```

## 请求示例

```bash
hcloud APIG DisassociateCertificate/v1 --cli-profile=profileName --certificate_id=value --domain_id=value --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
