# DeleteTranscodeProduct

删除转码产物。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/asset/transcode-product`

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
    optional    string    body    媒资Id
  --delete_infos.[N].group_id
    optional    string    body    模板组ID
  --delete_infos.[N].products.[N].url
    optional    string    body    删除的产物URL
  --delete_type
    optional    string    body    GROUP：模板组级删除。
    PRODUCT：产物级删除
```

## 请求示例

1. 执行 `hcloud VOD DeleteTranscodeProduct --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD DeleteTranscodeProduct --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_id": "value",
    "delete_infos": [
      {
        "group_id": "value",
        "products": [
          {
            "url": "value"
          }
        ]
      }
    ],
    "delete_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD DeleteTranscodeProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  asset_id
    string    媒资ID
  status
    string    SUCCESS：成功
    FAIL：失败
    PARTIAL_SUCCESS：部分成功
  deleted_products.[N].group_id
    string    模板组ID
  deleted_products.[N].products.[N].url
    string    删除的产物URL
  failed_products.[N].group_id
    string    模板组ID
  failed_products.[N].fail_reason
    string    模板组删除失败的原因
  failed_products.[N].products.[N].url
    string    删除产物的URL
  failed_products.[N].products.[N].fail_reason
    string    删除产物失败的原因
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_id": "string",
  "deleted_products": [
    {
      "group_id": "string",
      "products": [
        {
          "url": "string"
        }
      ]
    }
  ],
  "failed_products": [
    {
      "fail_reason": "string",
      "group_id": "string",
      "products": [
        {
          "fail_reason": "string",
          "url": "string"
        }
      ]
    }
  ],
  "status": "SUCCESS"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
