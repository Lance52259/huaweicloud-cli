# ListGcnResourceTags

查询中心网络标签。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/gcn/{{central_network_id}}/tags`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --central_network_id
    required    string    path    中心网络的ID。
```

## 请求示例

```bash
hcloud CC ListGcnResourceTags/v3 --cli-profile=profileName --central_network_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sys_tags
    array    所有标签。
  sys_tags.key
    string    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  sys_tags.value
    string    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  tags
    array    所有标签。
  tags.key
    string    -
  tags.value
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sys_tags": [
    {
      "key": "key",
      "value": "value"
    }
  ],
  "tags": [
    {
      "key": "key",
      "value": "value"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
