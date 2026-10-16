# ShowKeystoneMetadataFile

该接口可以用于查询keystone的Metadata文件。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3-ext/auth/OS-FEDERATION/SSO/metadata`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --unsigned
    optional    boolean    header    是否按SAML2.0规范对元数据做签名，默认为false。
```

## 请求示例

```bash
hcloud IAM ShowKeystoneMetadataFile/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
"xml"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
