# CreateResourceTag

用于给云服务的多个资源添加标签，每个资源最多可添加10个标签，每次最多支持批量操作20个资源。

- 云服务：TMS（TMS）
- 接口版本：v1
- 请求方式：`POST /v1.0/resource-tags/batch-create`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resources.[N].resource_id
    required    string    body    资源ID
  --resources.[N].resource_type
    required    string    body    资源类型
  --tags.[N].key
    required    string    body    键。
    最大长度36个字符。 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --tags.[N].value
    required    string    body    值。
    每个值最大长度43个字符，可以为空字符串。 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --project_id
    optional    string    body    项目ID，resource_type为region级别服务时为必选项。
```

## 请求示例

1. 执行 `hcloud TMS CreateResourceTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TMS CreateResourceTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "project_id": "value",
    "resources": [
      {
        "resource_id": "value",
        "resource_type": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud TMS CreateResourceTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  failed_resources.[N].resource_id
    string    资源ID。
  failed_resources.[N].resource_type
    string    资源类型。
  failed_resources.[N].error_code
    string    错误码
  failed_resources.[N].error_msg
    string    错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed_resources": [
    {
      "error_code": "TMS.0002",
      "error_msg": "Bad request",
      "resource_id": "e1eb7c40cbea4c8389cde527594a306d",
      "resource_type": "disk"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
