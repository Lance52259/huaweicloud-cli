# ShowMetadata

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)查询身份提供商导入到IAM中的Metadata文件。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3-ext/OS-FEDERATION/identity_providers/{{idp_id}}/protocols/{{protocol_id}}/metadata`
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
```

## 请求示例

```bash
hcloud IAM ShowMetadata/v3 --cli-profile=profileName --idp_id=value --protocol_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    Metadata的ID。
  idp_id
    string    身份提供商ID。
  entity_id
    string    Metadata文件中的entityID字段。
  protocol_id
    string    协议ID。
  domain_id
    string    用户所属账号ID。
  xaccount_type
    string    账号来源，默认为空。
  update_time
    string    导入或更新Metadata文件的时间。
  data
    string    Metadata文件的内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "$dataContent",
  "domain_id": "d78cbac186b744899480f25bd022f468",
  "entity_id": "https://idp.test.com/idp/shibboleth",
  "id": "11354739a6c940bc899fd9070ed1036d",
  "idp_id": "ACME",
  "protocol_id": "saml",
  "update_time": "2020-02-12T13:26:25.000000",
  "xaccount_type": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
