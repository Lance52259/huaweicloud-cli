# Logout

向IAM身份中心服务发送API调用，使相应的服务端IAM身份中心登录会话失效。

- 云服务：IdentityCenterPortalAPI（IdentityCenterPortalAPI）
- 接口版本：v1
- 请求方式：`POST /v1/logout`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --access-token
    required    string    header    创建令牌接口调用签发的访问令牌
```

## 请求示例

```bash
hcloud IdentityCenterPortalAPI Logout --cli-profile=profileName --access-token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
