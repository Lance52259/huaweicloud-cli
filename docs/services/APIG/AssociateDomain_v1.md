# AssociateDomain

用户自定义的域名，需要CNAME到API分组的子域名上才能生效，具体方法请参见[增加CNAME类型记录集](https://support.huaweicloud.com/usermanual-dns/dns_usermanual_0006.html)。
每个API分组下最多可绑定5个域名。绑定域名后，用户可通过自定义域名调用API。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`POST /v1.0/apigw/api-groups/{{group_id}}/domains`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    API分组编号
  --url_domain
    required    string    body    自定义域名。长度为0-255位的字符串，需要符合域名规范。
```

## 请求示例

```bash
hcloud APIG AssociateDomain/v1 --cli-profile=profileName --group_id=value --url_domain=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  url_domain
    string    自定义域名
  id
    string    域名的编号
  status
    integer    CNAME解析状态
    - 1 未解析
    - 2 解析中
    - 3 解析成功
    - 4 解析失败
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "c5e0d5ba62a34d26ad5c709ae22c1a17",
  "status": 3,
  "url_domain": "www.company.com"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
