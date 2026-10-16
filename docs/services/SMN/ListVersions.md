# ListVersions

查询SMN开放API支持的版本号。

- 云服务：SMN（SMN）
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
hcloud SMN ListVersions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].id
    string    版本ID（版本号），如v2。
  versions.[N].min_version
    string    若该版本API支持微版本，则返回支持的最小微版本号；若不支持微版本，则返回空。
  versions.[N].status
    string    版本状态，为如下3种：
    
    CURRENT：表示该版本为主推版本。
    
    SUPPORTED：表示为老版本，但是现在还继续支持。
    
    DEPRECATED：表示为废弃版本，存在后续删除的可能。
  versions.[N].updated
    string    版本发布时间，要求用UTC时间格式表示。如v2发布的时间2014-06-28T12:20:21Z。
  versions.[N].version
    string    若该版本API支持微版本，则返回支持的最大微版本号；若不支持微版本，则返回空。
  versions.[N].links.[N].href
    string    对应快捷链接。
  versions.[N].links.[N].rel
    string    快捷链接标记名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    {
      "id": "v2",
      "links": [
        {
          "href": "https://127.0.0.1/v2/",
          "rel": "self"
        }
      ],
      "min_version": "",
      "status": "CURRENT",
      "updated": "2018-09-19T00:00:00Z",
      "version": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
