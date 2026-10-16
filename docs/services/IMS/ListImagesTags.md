# ListImagesTags

该接口用于为查询租户的所有镜像上的标签。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/images/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud IMS ListImagesTags --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    标签的键。最大长度127个unicode字符，key不能为空。
  tags.[N].values.[N]
    array<string>    标签的值列表。每个值最大长度255个unicode字符，如果values为空列表，则标签的值可以是任意值。值列表中的值之间为或的关系。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key9",
      "values": [
        "value9"
      ]
    },
    {
      "key": "key8",
      "values": [
        ""
      ]
    },
    {
      "key": "key3",
      "values": [
        "valueXX",
        "value3"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
