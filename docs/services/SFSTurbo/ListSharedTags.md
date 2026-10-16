# ListSharedTags

查询租户所有共享的标签集合。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sfs-turbo/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    返回的标签个数
  --offset
    optional    integer    query    标签查询个数的偏移量
```

## 请求示例

```bash
hcloud SFSTurbo ListSharedTags --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    标签的键。
    
    最大长度128个字符。 key不能为空。
  tags.[N].values.[N]
    array<string>    值列表。每个值最大长度255个字符，如果values为空列表，则表示匹配任意值value。value之间为或的关系。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1",
        ""
      ]
    },
    {
      "key": "key2",
      "values": [
        "value1",
        "value2"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
