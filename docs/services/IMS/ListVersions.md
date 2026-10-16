# ListVersions

查询API的版本信息列表，包括API的版本兼容性、域名信息等。

- 云服务：IMS（IMS）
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
hcloud IMS ListVersions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].status
    string    接口状态。
  versions.[N].id
    string    接口ID。
  versions.[N].links.[N].href
    string    域名
  versions.[N].links.[N].rel
    string    域名描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    {
      "id": "v2.2",
      "links": [
        {
          "href": "https://image.az1.dc1.domainname.com/v2/",
          "rel": "self"
        }
      ],
      "status": "CURRENT"
    },
    {
      "id": "v2.1",
      "links": [
        {
          "href": "https://image.az1.dc1.domainname.com/v2/",
          "rel": "self"
        }
      ],
      "status": "SUPPORTED"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
