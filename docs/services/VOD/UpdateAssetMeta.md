# UpdateAssetMeta

修改媒资属性。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/asset/info`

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
    required    string    body    媒资ID。
  --category_id
    optional    integer    body    媒资分类id。
  --description
    optional    string    body    媒资描述，长度不超过1024个字节。
  --tags
    optional    string    body    媒资标签。
    
    单个标签不超过16个字节，最多不超过16个标签。
    
    多个用逗号分隔，UTF-8编码。
  --title
    optional    string    body    媒资标题，长度不超过128个字节，UTF-8编码。
```

## 请求示例

1. 执行 `hcloud VOD UpdateAssetMeta --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD UpdateAssetMeta --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_id": "value",
    "category_id": 1,
    "description": "value",
    "tags": "value",
    "title": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD UpdateAssetMeta --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10062",
  "error_msg": "Media asset or resource does not exist, please check."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
