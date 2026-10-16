# CreatePreheatingAsset

媒资发布后，可通过指定媒资ID或URL向CDN预热。用户初次请求时，将由CDN节点提供请求媒资，加快用户下载缓存时间，提高用户体验。单租户每天最多预热1000个。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/asset/preheating`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --asset_id
    optional    string    body    已发布媒资的ID。
  --urls.[N]
    optional    array<string>    body    已发布媒资的播放URL列表，一次最多只能预热10个URL。
```

## 请求示例

1. 执行 `hcloud VOD CreatePreheatingAsset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD CreatePreheatingAsset --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_id": "value",
    "urls": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD CreatePreheatingAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  task_id
    string    预热任务ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "task_id": "5199337c31c8e4622f1590735b13a263"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
