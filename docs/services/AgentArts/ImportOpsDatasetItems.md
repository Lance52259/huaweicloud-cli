# ImportOpsDatasetItems

该接口用于从本地文件或历史版本中将海量数据批量导入至指定评测集的草稿版本中，支持多种格式解析及灵活的写入模式。
适用场景：
- 评测集同步：将存储在OBS（对象存储服务）中的海量生产数据或标注数据自动化同步至评测系统。
- 评测集更替：利用全量覆盖模式（Overwrite），一键重置当前草稿版本的数据内容。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/datasets/{{dataset_id}}/items/import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dataset_id
    required    string    path    **参数解释：**
    评测集的唯一标识符（ID）
    **约束限制：**
    由英文、数字、“-”、“_”组成，长度为1到64个字符。
    **取值范围：**
    由英文、数字、连字符(-)、下划线(_)组成的1-64位字符串。
    **默认取值：**
    无。
  --get_obs_url
    optional    boolean    query    **参数解释：**
    获取OBS预签名URL标识。用于确定是否需要系统生成并返回用于大文件直传的临时上传链接。
    **约束限制：**
    仅在不使用 multipart/form-data 模式时启用。
    **取值范围：**
    true, false。
    **默认取值：**
    false。
  --obs_file_hash
    optional    string    query    **参数解释：**
    文件哈希值（SHA-256）。用于在服务端进行文件完整性校验，确保上传过程中数据未损坏或被篡改。
    **约束限制：**
    十六进制字符串，最大长度 256 个字符。
    **取值范围：**
    0到256字符。
    **默认取值：**
    不涉及。
  --obs_object_name
    optional    string    query    **参数解释：**
    OBS对象名称。指定待导入文件在对象存储（OBS）中的完整存储路径或文件名。
    **约束限制：**
    字符串长度限制为0到10000个字符。
    **取值范围：**
    0到10000 字符。
    **默认取值：**
    不涉及。
  --overwrite
    optional    boolean    query    **参数解释：**
    覆盖模式开关。决定在导入新数据前是否清空草稿版本中的现有数据。
    **约束限制：**
    不涉及。
    **取值范围：**
    - `true`: 覆盖模式，执行清空操作。
    - `false`: 追加模式，保留现有数据。
    **默认取值：**
    false。
  --source_version_id
    optional    string    query    **参数解释：**
    源版本ID。用于指定在数据还原或复制操作中作为参考的基础版本。
    **约束限制：**
    长度为0到100个字符。
    **取值范围：**
    0到100字符。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ImportOpsDatasetItems --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ImportOpsDatasetItems --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "dataset_id": "value"
  },
  "query": {
    "get_obs_url": true,
    "obs_file_hash": "value",
    "obs_object_name": "value",
    "overwrite": true,
    "source_version_id": "value"
  }
}
```

```bash
hcloud AgentArts ImportOpsDatasetItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  import_task_id
    string    **参数解释：**
    系统为本次导入操作生成的异步任务唯一标识符。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
  obs_url
    string    **参数解释：**
    用于将本地数据文件直接上传至对象存储（OBS）的预签名 URL 地址。
    **取值范围：**
    合法的 HTTP/HTTPS 协议 URL 字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "import_task_id": "550e8400-e29b-41d4-a716-446655440001",
  "obs_url": "http://obs.cn-north-7.ulanqab.huawei.com/doc"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
