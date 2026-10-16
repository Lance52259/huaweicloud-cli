# ListVersion

获取版本号列表

- 云服务：DSS（DSS）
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
hcloud DSS ListVersion --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].id
    string    版本id
  versions.[N].links.rel
    string    链接的描述。
  versions.[N].links.href
    string    版本号查询链接。
  versions.[N].status
    string    版本状态
  versions.[N].updated
    string    版本上线时间
  versions.[N].version
    string    微版本最大值，如果没有微版本则为空
  versions.[N].min_version
    string    微版本最小值，如果没有微版本则为空
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    {
      "id": "v1",
      "links": {
        "href": "https://dss.br-iaas-odin1.huaweicloud.com/v1",
        "rel": "self"
      },
      "min_version": "",
      "status": "CURRENT",
      "updated": "2017-11-30T00:00:00Z",
      "version": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
