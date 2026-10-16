# ShowAgency

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)查询委托详情。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-AGENCY/agencies/{{agency_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agency_id
    required    string    path    待查询的委托ID，获取方式请参见：[获取委托名、委托ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
```

## 请求示例

```bash
hcloud IAM ShowAgency/v3 --cli-profile=profileName --agency_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agency.create_time
    string    委托创建时间。
  agency.description
    string    委托描述信息。
  agency.domain_id
    string    委托方账号ID。
  agency.duration
    string    委托的期限。取值为"FOREVER"或“null”表示委托的期限为永久，取值为24表示委托的期限为一天，或为24小时。
  agency.expire_time
    string    委托过期时间。“null”表示不过期。
  agency.id
    string    委托ID。
  agency.name
    string    委托名。
  agency.trust_domain_id
    string    被委托方账号ID。
  agency.trust_domain_name
    string    被委托方账号名。
  agency.agency_urn
    string    委托URN。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency": {
    "create_time": "2020-01-04T03:37:16.000000",
    "description": "",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "duration": "FOREVER",
    "expire_time": null,
    "id": "0760a9e2a60026664f1fc0031f9f205e",
    "name": "IAMAgency",
    "trust_domain_id": "a2cd82a33fb043dc9304bf72a0f38f00",
    "trust_domain_name": "IAMDomainB"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
