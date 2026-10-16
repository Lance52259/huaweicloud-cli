# DeleteTtscVocabularyConfigs

该接口用于删除TTS租户级自定义读法配置。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/ttsc/vocabulary-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --limit
    optional    integer    query    查询数量
  --offset
    optional    integer    query    查询偏移量,若超过最大数量，则返回最后一页
  --id.[N]
    optional    array<string>    body    自定义读法id
```

## 请求示例

1. 执行 `hcloud MetaStudio DeleteTtscVocabularyConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio DeleteTtscVocabularyConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "id": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud MetaStudio DeleteTtscVocabularyConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
