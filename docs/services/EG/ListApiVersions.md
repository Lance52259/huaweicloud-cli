# ListApiVersions

获取服务支持的API版本列表。

- 云服务：EG（EG）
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
hcloud EG ListApiVersions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].id
    string    版本号，如v1
  versions.[N].links.[N].href
    string    href属性
  versions.[N].links.[N].rel
    string    rel属性
  versions.[N].version
    string    若该版本API支持微版本，则为支持的最大微版本号，如果不支持微版本，则为空
  versions.[N].min_version
    string    若该版本API支持微版本，则为支持的最小微版本号，如果不支持微版本，则为空
  versions.[N].status
    string    版本状态，支持CURRENT：推荐版本；SUPPORTED：老版本，仍支持使用；DEPRECATED：废弃版本，后续会删除
  versions.[N].updated
    string    版本发布UTC时间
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
          "href": "https://eg.cn-north-4.myhuaweicloud.com/v1",
          "rel": "self"
        }
      ],
      "min_version": "",
      "status": "CURRENT",
      "updated": "2022-04-19T12:20:10Z",
      "version": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
