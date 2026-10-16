# ListVersions

查询接口版本信息列表。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud EVS ListVersions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 300）

```json
{
  "versions": [
    {
      "id": "v1.0",
      "links": [
        {
          "href": "http://docs.openstack.org/",
          "rel": "describedby",
          "type": "text/html"
        },
        {
          "href": "https://evs.localdomain.com/v1",
          "rel": "self"
        }
      ],
      "media-types": [
        {
          "base": "application/json",
          "type": "application/vnd.openstack.volume+json;version=1"
        },
        {
          "base": "application/xml",
          "type": "application/vnd.openstack.volume+xml;version=1"
        }
      ],
      "min_version": "",
      "status": "SUPPORTED",
      "updated": "2014-06-28T12:20:21Z",
      "version": ""
    },
    {
      "id": "v2.0",
      "links": [
        {
          "href": "http://docs.openstack.org/",
          "rel": "describedby",
          "type": "text/html"
        },
        {
          "href": "https://evs.localdomain.com/v2",
          "rel": "self"
        }
      ],
      "media-types": [
        {
          "base": "application/json",
          "type": "application/vnd.openstack.volume+json;version=1"
        },
        {
          "base": "application/xml",
          "type": "application/vnd.openstack.volume+xml;version=1"
        }
      ],
      "min_version": "",
      "status": "SUPPORTED",
      "updated": "2014-06-28T12:20:21Z",
      "version": ""
    },
    {
      "id": "v3.0",
      "links": [
        {
          "href": "http://docs.openstack.org/",
          "rel": "describedby",
          "type": "text/html"
        },
        {
          "href": "https://evs.localdomain.com/v3",
          "rel": "self"
        }
      ],
      "media-types": [
        {
          "base": "application/json",
          "type": "application/vnd.openstack.volume+json;version=1"
        },
        {
          "base": "application/xml",
          "type": "application/vnd.openstack.volume+xml;version=1"
        }
      ],
      "min_version": "3.0",
      "status": "CURRENT",
      "updated": "2016-02-08T12:20:21Z",
      "version": "3.0"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "string",
    "message": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
