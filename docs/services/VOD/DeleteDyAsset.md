# DeleteDyAsset

## 典型场景 ##
  斗鱼删除桶文件及媒资表数据。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/asset/customization/object`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --bucket
    required    string    query    obs桶名称
  --object
    required    array<string>    query    obs文件路径，不包含桶名
  --callback_url
    optional    string    query    回调地址
  --session_context
    optional    string    query    用户透传信息
```

## 请求示例

1. 执行 `hcloud VOD DeleteDyAsset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD DeleteDyAsset --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "bucket": "value",
    "callback_url": "value",
    "object": [
      "value1"
    ],
    "session_context": "value"
  }
}
```

```bash
hcloud VOD DeleteDyAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
