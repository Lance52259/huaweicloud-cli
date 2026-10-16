# ShowApiVersion

返回API指定版本的版本信息。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /{{api_version}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --api_version
    required    string    path    版本号，例如v2.0
```

## 请求示例

```bash
hcloud VPC ShowApiVersion/v2 --cli-profile=profileName --api_version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].name
    string    资源名称
  resources.[N].collection
    string    资源集合名称
  resources.[N].links.[N].href
    string    API链接
  resources.[N].links.[N].rel
    string    API链接与该API版本的关系
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "collection": "subnets",
      "links": [
        {
          "href": "https://vpc.systems.com/v2.0/subnets",
          "rel": "self"
        }
      ],
      "name": "subnet"
    },
    {
      "collection": "networks",
      "links": [
        {
          "href": "https://vpc.systems.com/v2.0/networks",
          "rel": "self"
        }
      ],
      "name": "network"
    },
    {
      "collection": "ports",
      "links": [
        {
          "href": "https://vpc.systems.com/v2.0/ports",
          "rel": "self"
        }
      ],
      "name": "port"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
