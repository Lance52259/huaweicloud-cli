# CheckVersion

获取指定版本ID的API版本信息

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /{{version}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --version
    required    string    path    版本
```

## 请求示例

```bash
hcloud ROMA CheckVersion --cli-profile=profileName --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version.id
    string    API版本ID，如v1
  version.version
    string    API的最大微版本号，不支持固定填空
  version.min_version
    string    API的最小微版本号，不支持固定填空
  version.status
    string    API版本状态
     - 取值：
       - CURRENT：主推版本
       - SUPPORTED：老版本，仍继续支持
       - DEPRECATED：废弃版本，后续可能会删除
  version.updated
    number    API版本发布UTC时间
  version.links.[N].rel
    string    用途
  version.links.[N].href
    string    该用途的URL
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "version": {
    "id": "v2",
    "links": [
      {
        "href": "https://roma.cn-north-4.myhuaweicloud.com/v2",
        "rel": "self"
      }
    ],
    "min_version": "",
    "status": "CURRENT",
    "updated": "2020-06-28T12:20:21Z",
    "version": ""
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
