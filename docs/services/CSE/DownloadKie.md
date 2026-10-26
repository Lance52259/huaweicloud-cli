# DownloadKie

导出kie配置

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/kie/download`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CSE DownloadKie --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE DownloadKie --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSE DownloadKie --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
