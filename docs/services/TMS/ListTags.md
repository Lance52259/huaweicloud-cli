# ListTags

查询指定区域和实例类型中租户的所有标签

- 云服务：TMS（TMS）
- 接口版本：v1
- 请求方式：`GET /v1.0/tags`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    query    项目ID
  --resource_types
    required    string    query    资源类型
  --tag_types
    required    string    query    标签类型
```

## 请求示例

```bash
hcloud TMS ListTags --cli-profile=profileName --project_id=value --resource_types=value --tag_types=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    标签键
  tags.[N].values.[N]
    array<string>    标签值列表
  errors.[N].project_id
    string    项目ID
  errors.[N].resource_type
    string    资源类型
  errors.[N].error_code
    string    错误码
  errors.[N].error_msg
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errors": [
    {
      "error_code": "TMS.0002",
      "error_msg": "Bad request",
      "project_id": "e1eb7c40cbea4c8389cde527594a306d",
      "resource_type": "disk"
    }
  ],
  "tags": [
    {
      "key": "env",
      "values": [
        "test",
        "prod"
      ]
    },
    {
      "key": "flag",
      "values": [
        "0",
        "1"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
