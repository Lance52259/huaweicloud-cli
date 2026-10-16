# CheckUrlSourceListFileFormat

检查url来源列表文件格式是否有效

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/objectstorage/buckets/url-source-list-file`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ak
    required    string    body    目的端桶的AK（最大长度100个字符）。
  --list_file_key
    required    string    body    对象列表文件或URL列表文件对象名。
  --obs_bucket
    required    string    body    存放对象列表文件的OBS桶名。
    请确保与目的端桶处于同一区域，否则将导致任务创建失败。
  --region
    required    string    body    桶所处的区域。
  --sk
    required    string    body    目的端桶的SK（最大长度100个字符）。
```

## 请求示例

1. 执行 `hcloud OMS CheckUrlSourceListFileFormat --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OMS CheckUrlSourceListFileFormat --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ak": "value",
    "list_file_key": "value",
    "obs_bucket": "value",
    "region": "value",
    "sk": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OMS CheckUrlSourceListFileFormat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
