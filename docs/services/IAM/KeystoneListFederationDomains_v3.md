# KeystoneListFederationDomains

该接口用于查询联邦用户可以访问的账号列表。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。
> - 推荐使用[查询IAM用户可以访问的账号详情](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=IAM&api=KeystoneQueryAccessibleDomainDetailsToUser)，该接口可以返回相同的响应格式。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/OS-FEDERATION/domains`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IAM KeystoneListFederationDomains/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domains.[N].enabled
    boolean    是否启用账号，true为启用，false为停用，默认为true。
  domains.[N].id
    string    账号ID。
  domains.[N].name
    string    账号名。
  domains.[N].links.self
    string    资源链接地址。
  domains.[N].description
    string    账号的描述信息。
  links.self
    string    资源链接地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domains": [
    {
      "description": "",
      "enabled": true,
      "id": "d78cbac186b744899480f25bd022f468",
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/domains/d78cbac186b744899480f25bd022f468"
      },
      "name": "IAMDomain"
    }
  ],
  "links": {
    "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/domains"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
