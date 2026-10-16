# ShowVersion

查询接口的指定版本信息。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /{{version}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --version
    required    string    path    查询的目标版本号。
    取值为：v1、v2、v3。
```

## 请求示例

```bash
hcloud EVS ShowVersion --cli-profile=profileName --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].id
    string    接口版本的ID
  versions.[N].links.[N].href
    string    对应的快捷链接。
  versions.[N].links.[N].rel
    string    快捷链接标记名称。
  versions.[N].media-types.[N].base
    string    文本类型
  versions.[N].media-types.[N].type
    string    返回类型
  versions.[N].min_version
    string    接口版本的最小版本号
  versions.[N].status
    string    接口版本的状态
  versions.[N].updated
    string    接口版本更新时间
  versions.[N].version
    string    接口版本的版本号信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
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
