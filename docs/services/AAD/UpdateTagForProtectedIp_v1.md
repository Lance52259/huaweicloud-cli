# UpdateTagForProtectedIp

防护对象设置标签

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`PUT /v1/cnad/protected-ips/tags`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    body    防护ip的id
  --tag
    required    string    body    本地标签
```

## 请求示例

```bash
hcloud AAD UpdateTagForProtectedIp/v1 --cli-profile=profileName --id=value --tag=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
