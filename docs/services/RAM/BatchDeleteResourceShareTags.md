# BatchDeleteResourceShareTags

删除资源共享实例指定的标签。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/resource-shares/{{resource_share_id}}/tags/delete`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --resource_share_id
    required    string    path    资源共享实例的ID。
  --tags.[N].key
    required    string    body    标签"键"的标识符或名称。
  --tags.[N].value
    optional    string    body    标签"键"对应的"值"。您可以将标签的值设置为空字符串，但不能设置为null。
```

## 请求示例

1. 执行 `hcloud RAM BatchDeleteResourceShareTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM BatchDeleteResourceShareTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "resource_share_id": "value"
  }
}
```

```bash
hcloud RAM BatchDeleteResourceShareTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
