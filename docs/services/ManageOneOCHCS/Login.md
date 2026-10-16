# Login

第三方用户的登录验证

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /services/care/login`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-auth-key
    required    string    header    第三方账户的密码
  --x-auth-user
    required    string    header    第三方账户名称
```

## 请求示例

```bash
hcloud ManageOneOCHCS Login --cli-profile=profileName --x-auth-key=value --x-auth-user=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
