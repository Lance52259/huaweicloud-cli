# ShowApiVersion

查询指定的企业项目API版本号详情

- 云服务：EPS（EPS）
- 接口版本：v1
- 请求方式：`GET /{{api_version}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --api_version
    required    string    path    版本ID（版本号），如v1.0。
```

## 请求示例

```bash
hcloud EPS ShowApiVersion --cli-profile=profileName --api_version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version.id
    string    版本ID（版本号），如v1.0。
  version.links.[N].href
    string    API的URL地址。
  version.links.[N].rel
    string    self。
  version.version
    string    若该版本API支持微版本，则返回支持的最大微版本号，如果不支持微版本，则返回空。
  version.status
    string    版本状态，为如下3种：
    CURRENT：表示该版本为主推版本。
    SUPPORTED：表示为老版本，但是现在还继续支持。
    DEPRECATED：表示为废弃版本，存在后续删除的可能。
  version.updated
    string    版本发布时间，采用UTC时间表示。如v1.0发布的时间2016-12-09T00:00:00Z。
  version.min_version
    string    若该版本API 支持微版本，则返回支持的最小微版本号， 如果不支持微版本，则返回空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "version": {
    "id": "v1.0",
    "links": [
      {
        "href": "https://API的URL地址/v1.0",
        "rel": "self"
      }
    ],
    "min_version": "",
    "status": "CURRENT",
    "updated": "2016-12-09T00:00:00Z",
    "version": ""
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
