# ShowDehVersion

返回专属主机指定版本的信息。

- 云服务：DeH（DeH）
- 接口版本：v1
- 请求方式：`GET /{{api_version}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --api_version
    required    string    path    API版本号。例如：v1.0
```

## 请求示例

```bash
hcloud DeH ShowDehVersion --cli-profile=profileName --api_version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version.id
    string    API版本ID。
  version.links.[N].href
    string    API的url地址。
  version.links.[N].rel
    string    API的url地址依赖。
  version.min_version
    string    若该版本API支持微版本，则为支持的最小微版本号；如果不支持微版本，则为空。
  version.status
    string    API版本状态：
    
    CURRENT：表示该版本为主推版本。
    
    SUPPORTED：表示为老版本，但是现在还在继续支持。
    
    DEPRECATED：表示为废弃版本，存在后续删除的可能。
  version.updated
    string    API版本更新时间，用UTC时间表示。
  version.version
    string    若该版本API支持微版本，则为支持的最大微版本号
    
    如果不支持微版本，则为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "version": {
    "id": "v1.0",
    "links": [
      {
        "href": "https//deh.dc1.domainname.com/v1.0/",
        "rel": "self"
      }
    ],
    "min_version": "",
    "status": "SUPPORTED",
    "updated": "2016-12-01T11:33:21Z",
    "version": ""
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
