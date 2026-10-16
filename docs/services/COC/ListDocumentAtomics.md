# ListDocumentAtomics

获取原子能力列表。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/atomics`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    string    query    -
  --offset
    optional    string    query    -
```

## 请求示例

```bash
hcloud COC ListDocumentAtomics --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].atomic_unique_key
    string    原子能力唯一标识
  data.[N].atomic_name_zh
    string    中文名
  data.[N].atomic_name_en
    string    英文名
  data.[N].tags.[N]
    array<string>    标签信息：CLOUD_API、FUNCTION
  total
    integer    总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "atomic_name_en": "string",
      "atomic_name_zh": "string",
      "atomic_unique_key": "string",
      "tags": [
        "string"
      ]
    }
  ],
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
