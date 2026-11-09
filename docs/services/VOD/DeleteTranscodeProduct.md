# DeleteTranscodeProduct

删除转码产物。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/asset/transcode-product`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud VOD DeleteTranscodeProduct --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD DeleteTranscodeProduct --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asset_id": "string",
    "delete_infos": [
      {
        "group_id": "string",
        "products": [
          {
            "url": "string"
          }
        ]
      }
    ],
    "delete_type": "GROUP"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VOD DeleteTranscodeProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
