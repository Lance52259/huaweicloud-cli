# RemoveResourceLevel

删除资源分级，删除资源等级会导致归属于该等级的资源的合规结果清空

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{domain_id}}/resource-levels/{{level_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID
  --level_id
    required    string    path    资源等级ID
```

## 请求示例

```bash
hcloud BCC RemoveResourceLevel --cli-profile=profileName --domain_id=value --level_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
