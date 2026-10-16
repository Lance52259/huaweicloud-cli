# DeleteAssets

删除媒资。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`DELETE /v1.0/{{project_id}}/asset`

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
    required    array<string>    query    媒资ID，支持一次删除多个媒资，批量删除时以逗号分隔。
  --delete_type
    optional    string    query    删除类型，当值为origin时只删除源文件，保留转码后文件。
```

## 请求示例

1. 执行 `hcloud VOD DeleteAssets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD DeleteAssets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_id": [
      "value1"
    ],
    "delete_type": "value"
  }
}
```

```bash
hcloud VOD DeleteAssets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  delete_result_array.[N].asset_id
    string    媒资ID。
  delete_result_array.[N].status
    string    删除状态。
    
    取值如下：
    - DELETED：已删除。
    - FAILED：删除失败。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "delete_result_array": [
    {
      "asset_id": "f488337c31c8e4622f1590735b134c65",
      "status": "DELETED"
    }
  ]
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "VOD.10062",
  "error_msg": "Media asset or resource does not exist, please check."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
