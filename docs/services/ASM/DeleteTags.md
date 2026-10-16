# DeleteTags

批量删除标签

- 云服务：ASM（ASM）
- 接口版本：v1
- 请求方式：`DELETE /v2/{{projectid}}/{{resourcetype}}/{{resourceid}}/tags/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --projectid
    required    string    path    -
  --resourceid
    required    string    path    -
  --resourcetype
    required    string    path    -
  --sys_tags.[N].key
    optional    string    body    键。最大长度128个字符。
    key需要满足3.1 KEY字符集规范
  --sys_tags.[N].value
    optional    string    body    值。每个值最大长度255个字符， value需要满足3.2 VALUE字符集规范
  --tags.[N].key
    optional    string    body    键。最大长度128个字符。
    key需要满足3.1 KEY字符集规范
  --tags.[N].value
    optional    string    body    值。每个值最大长度255个字符， value需要满足3.2 VALUE字符集规范
```

## 请求示例

1. 执行 `hcloud ASM DeleteTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ASM DeleteTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "sys_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "projectid": "value",
    "resourceid": "value",
    "resourcetype": "value"
  }
}
```

```bash
hcloud ASM DeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
