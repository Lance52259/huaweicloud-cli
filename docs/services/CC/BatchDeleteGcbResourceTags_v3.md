# BatchDeleteGcbResourceTags

批量删除账户全域互联带宽资源标签

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/gcb/{{resource_id}}/tags/delete`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_id
    required    string    path    资源唯一标识符。
  --tags.[N].key
    required    string    body    键
  --tags.[N].value
    required    string    body    值
```

## 请求示例

```bash
hcloud CC BatchDeleteGcbResourceTags/v3 --cli-profile=profileName --resource_id=value --tags.[N].key=value --tags.[N].value=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
