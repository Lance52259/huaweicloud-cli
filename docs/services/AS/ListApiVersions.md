# ListApiVersions

查询弹性伸缩API所有版本信息

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud AS ListApiVersions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].id
    string    API版本ID。
  versions.[N].links.[N].href
    string    API的URL地址。
  versions.[N].links.[N].rel
    string    API的URL依赖。
  versions.[N].min_version
    string    该版本API支持的最小微版本号。
  versions.[N].status
    string    版本状态，为如下3种：CURRENT：表示该版本为主推版本；SUPPORT：表示为老版本，但是现在还继续支持；DEPRECATED：表示为废弃版本，存在后续删除的可能。
  versions.[N].update
    string    版本发布时间，使用UTC时间。
  versions.[N].version
    string    该版本API支持的最大微版本号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    {
      "id": "v1",
      "links": [
        {
          "href": "https://as.XXX.mycloud.com/autoscaling-api/v1/",
          "rel": "self"
        }
      ],
      "min_version": "",
      "status": "CURRENT",
      "updated": "2016-06-30T00:00:00Z",
      "version": ""
    },
    {
      "id": "v2",
      "links": [
        {
          "href": "https://as.XXX.mycloud.com/autoscaling-api/v2/",
          "rel": "self"
        }
      ],
      "min_version": "",
      "status": "SUPPORTED",
      "updated": "2018-03-30T00:00:00Z",
      "version": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
