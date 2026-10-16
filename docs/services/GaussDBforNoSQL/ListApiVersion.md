# ListApiVersion

查询当前支持的API版本信息列表。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ListApiVersion --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].id
    string    API版本号。
  versions.[N].links.[N].href
    string    对应该API的URL，该字段为""。
  versions.[N].links.[N].rel
    string    值为“self”，表示URL为本地链接。
  versions.[N].status
    string    版本状态。
    取值为“CURRENT”，表示该版本目前已对外公布。
  versions.[N].version
    string    API版本的子版本信息。
  versions.[N].min_version
    string    API版本的最小版本号。
  versions.[N].updated
    string    版本更新时间。格式为“yyyy-mm-dd Thh:mm:ssZ”。其中，T指某个时间的开始，Z指UTC时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    {
      "id": "v3",
      "links": [],
      "min_version": "",
      "status": "CURRENT",
      "updated": "2017-02-07T17:34:02Z",
      "version": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
