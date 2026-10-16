# RemoveResourceLevel

删除资源分级，删除资源等级会导致归属于该等级的资源的合规结果清空

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{domain_id}}/resource-levels/{{level_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
