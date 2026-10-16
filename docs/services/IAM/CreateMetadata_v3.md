# CreateMetadata

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)导入Metadata文件。

账号在使用联邦认证功能前，需要先将Metadata文件导入到IAM中。Metadata文件是SAML 2.0协议约定的接口文件，包含访问接口地址和证书信息，请找企业管理员获取企业IdP的Metadata文件。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST /v3-ext/OS-FEDERATION/identity_providers/{{idp_id}}/protocols/{{protocol_id}}/metadata`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --idp_id
    required    string    path    身份提供商ID。
  --protocol_id
    required    string    path    协议ID。
  --domain_id
    required    string    body    用户所属账号ID。
  --metadata
    required    string    body    该字段为用户IdP服务器的Metadata文件的内容。
  --xaccount_type
    required    string    body    该字段为标识租户来源字段，默认为空。
```

## 请求示例

1. 执行 `hcloud IAM CreateMetadata/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM CreateMetadata/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domain_id": "value",
    "metadata": "value",
    "xaccount_type": "value"
  },
  "path": {
    "idp_id": "value",
    "protocol_id": "value"
  }
}
```

```bash
hcloud IAM CreateMetadata/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  message
    string    导入结果信息。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "message": "Import metadata successful"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
