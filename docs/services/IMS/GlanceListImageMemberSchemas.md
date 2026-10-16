# GlanceListImageMemberSchemas

该接口主要用于查询镜像成员列表视图，通过视图，用户可以了解到镜像成员包含哪些属性，同时也可以了解每个属性的数据类型。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`GET /v2/schemas/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IMS GlanceListImageMemberSchemas --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  links.[N].href
    string    域名
  links.[N].rel
    string    域名描述
  name
    string    视图名称。
  properties
    object    镜像属性说明，主要是对基础属性的说明，包含每个属性的取值类型，用途。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": [
    {
      "href": "{schema}",
      "rel": "describedby"
    }
  ],
  "name": "members",
  "properties": {
    "members": {
      "items": {
        "name": "member",
        "properties": {
          "created_at": {
            "description": "Date and time of image member creation",
            "type": "string"
          },
          "image_id": {
            "description": "An identifier for the image",
            "pattern": "^([0-9a-fA-F]){8}-([0-9a-fA-F]){4}-([0-9a-fA-F]){4}-([0-9a-fA-F]){4}-([0-9a-fA-F]){12}$",
            "type": "string"
          },
          "member_id": {
            "description": "An identifier for the image member (tenantId)",
            "type": "string"
          },
          "schema": {
            "readOnly": true,
            "type": "string"
          },
          "status": {
            "description": "The status of this image member",
            "enum": [
              "pending",
              "accepted",
              "rejected"
            ],
            "type": "string"
          },
          "updated_at": {
            "description": "Date and time of last modification of image member",
            "type": "string"
          }
        }
      },
      "type": "array"
    },
    "schema": {
      "type": "string"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
