# ListTags

查询资源标签。此API为历史API，请优先使用《查询云连接实例的标签信息》、《查询带宽包的标签信息》。

- 云服务：CC（CC）
- 接口版本：v2
- 请求方式：`GET /v3/{{domain_id}}/ccaas/{{resource_type}}/{{resource_id}}/tags`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --resource_id
    required    string    path    资源ID
  --resource_type
    required    string    path    资源类型:
    - cloud-connection: 云连接
    - bandwidth-package: 带宽包
```

## 请求示例

```bash
hcloud CC ListTags/v2 --cli-profile=profileName --domain_id=value --resource_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    },
    {
      "key": "key2",
      "value": "value3"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
