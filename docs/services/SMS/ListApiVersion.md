# ListApiVersion

查询主机迁移服务的API版本信息

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud SMS ListApiVersion --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].id
    string    API版本号。
  versions.[N].links.[N].href
    string    API的url地址。
  versions.[N].links.[N].rel
    string    取值为“self”，表示href为本地链接。
  versions.[N].status
    string    版本状态。 SUPPORTED表示支持的版本
  versions.[N].updated
    string    版本更新时间。 格式为“yyyy-mm-ddThh:mm:ssZ”。 其中，T指某个时间的开始；Z指UTC时间。例如：2018-09-30T00:00:00Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    {
      "id": "v3",
      "links": [
        {
          "href": "https://{endpoint}/",
          "rel": "self"
        }
      ],
      "status": "SUPPORTED",
      "updated": "2020-09-02T17:50:00Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
