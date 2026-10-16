# ShowVersion

查询API的版本信息列表，包括API的版本兼容性、域名信息等。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`GET /{{version}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --version
    required    string    path    API版本号。例如：v2.0
```

## 请求示例

```bash
hcloud IMS ShowVersion --cli-profile=profileName --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 300）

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
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
