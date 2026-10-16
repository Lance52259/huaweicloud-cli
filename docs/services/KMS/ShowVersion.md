# ShowVersion

- 功能介绍：查指定API版本信息。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`GET /{{version_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --version_id
    required    string    path    API版本号
```

## 请求示例

```bash
hcloud KMS ShowVersion --cli-profile=profileName --version_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version
    object    描述version 对象的列表，详情请参见 ApiVersionDetail字段数据结构说明。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "v1.0",
  "links": [
    {
      "href": "https://kms.region_id.domain.com/v1.0/",
      "rel": "self"
    }
  ],
  "min_version": "",
  "status": "CURRENT",
  "updated": "2016-10-29T02:00:00Z",
  "version": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
