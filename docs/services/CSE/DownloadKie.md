# DownloadKie

导出kie配置

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/kie/download`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --x-engine-id
    required    string    header    微服务引擎ID。
  --X-Enterprise-Project-ID
    optional    string    header    如果不带则默认企业项目为"default"，ID为"0"
  --label
    optional    string    query    按label过滤项导出，格式为：{标签key}:{标签value}
  --match
    optional    string    query    对label过滤项的匹配选项，如果值为exact：表示严格匹配，包括label个数和内容相等；不填表示包含匹配
  --ids.[N]
    required    array<string>    body    配置ID的集合
```

## 请求示例

1. 执行 `hcloud CSE DownloadKie --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE DownloadKie --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "label": "value",
    "match": "value"
  }
}
```

```bash
hcloud CSE DownloadKie --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metadata.version
    string    版本号
  metadata.annotations
    object    导出文件的其他信息
  data.[N].id
    string    配置项的id。
  data.[N].key
    string    配置项的key。
  data.[N].labels
    object    配置项的标签
  data.[N].value
    string    配置项的值。
  data.[N].value_type
    string    配置项value的类型。
  data.[N].status
    string    配置项的状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "id": "46f9ae5f0d36c438d5d70392b42a2a1072879e8f7e373af4c021d1155bb5c4ac",
      "key": "string",
      "labels": {
        "key": "value"
      },
      "status": "enabled",
      "value": "string",
      "value_type": "text"
    }
  ],
  "metadata": {
    "annotations": {},
    "version": "1.0.0"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
