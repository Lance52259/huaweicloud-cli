# ListScriptResourceTags

查询资源标签列表。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/script/{{resource_type}}/tags`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_type
    required    string    path    资源类型：
    - coc:script
  --limit
    optional    string    query    查询的限制数量。
  --offset
    optional    string    query    查询的起始位置。
```

## 请求示例

```bash
hcloud COC ListScriptResourceTags --cli-profile=profileName --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.tags.[N].key
    string    标签的key。
  data.tags.[N].values.[N]
    array<string>    标签的key对应的全部value。
  data.total
    integer    总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "tags": [
      {
        "key": "22",
        "values": [
          "33"
        ]
      },
      {
        "key": "11",
        "values": [
          "2"
        ]
      }
    ],
    "total": 2
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
