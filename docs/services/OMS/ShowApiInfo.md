# ShowApiInfo

查询对象存储迁移服务指定API版本信息。

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`GET /{{version}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --version
    required    string    path    版本信息。
```

## 请求示例

```bash
hcloud OMS ShowApiInfo --cli-profile=profileName --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    版本号，例如v1。
  links.[N].href
    string    链接地址。
  links.[N].rel
    string    取值为“self”，表示href为本地链接。
  status
    string    版本状态。
    
    取值“CURRENT”，表示该版本为主推版本。
    
    取值"SUPPORTED"，表示支持该版本。
    
    取值“DEPRECATED”，表示为废弃版本，存在后续删除的可能。
  updated
    string    版本更新时间。
    
    格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指UTC时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "v2",
  "links": [
    {
      "href": "https://oms.cn-north-1.myhuaweicloud.com/v1/",
      "rel": "self"
    }
  ],
  "status": {
    "default": "SUPPORTED",
    "description": "状态类型，默认为SUPPORTED。\nCURRENT：表示该版本为主推版本\nDEPRECATED：表示为废弃版本，存在后续删除的可能\nSUPPORTED：表示支持该版本，默认",
    "enum": [
      "CURRENT",
      "DEPRECATED",
      "SUPPORTED"
    ],
    "example": "SUPPORTED",
    "type": "string"
  },
  "updated": "2020-04-01T12:00:00Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
