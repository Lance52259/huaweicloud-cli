# NovaShowVersion

返回指定版本的信息。
为了支持功能不断扩展，Nova API支持版本号区分。Nova中有两种形式的版本号：

- "主版本号": 具有独立的url。
- "微版本号": 通过Http请求头X-OpenStack-Nova-API-Version来使用，从2.27版本后更改为OpenStack-API-Version。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /{{api_version}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --api_version
    required    string    path    API版本号。例如: v2
```

## 请求示例

```bash
hcloud ECS NovaShowVersion --cli-profile=profileName --api_version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version.id
    string    所讨论的版本的通用名称。仅仅是信息性的，它没有真正的语义。
  version.links.[N].href
    string    相应资源的链接。
  version.links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
  version.media-types.[N].base
    string    基础类型。
  version.media-types.[N].type
    string    媒体类型。
  version.min_version
    string    如果API的这个版本支持微版本，则支持最小的微版本。如果不支持微版本，这将是空字符串。
  version.status
    string    这个是API版本的状态。
    
    可以是：
    
    - CURRENT这是使用的API的首选版本；
    - SUPPORTED：这是一个较老的，但仍然支持的API版本；
    - DEPRECATED：一个被废弃的API版本，该版本将被删除
  version.updated
    string    一个有特定值的字符串。API版本为2.0时，值为'2011-01-21T11:33:21Z' ，API版本是2.1时，值为' 2013-07-23T11:33:21Z'。
  version.version
    string    如果API的这个版本支持微版本，则支持最大的微版本。如果不支持微版本，这将是空字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "version": {
    "id": "v2.1",
    "links": [
      {
        "href": "https://ecs.cn-north-1.myhuaweicloud.com/v2.1/",
        "rel": "self"
      },
      {
        "href": "http://docs.openstack.org/",
        "rel": "describedby",
        "type": "text/html"
      }
    ],
    "media-types": [
      {
        "base": "application/json",
        "type": "application/vnd.openstack.compute+json;version=2.1"
      }
    ],
    "min_version": "2.1",
    "status": "CURRENT",
    "updated": "2013-07-23T11:33:21Z",
    "version": "2.60"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
