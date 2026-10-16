# ListAssetSummary

该接口用于查询媒体资产库中指定的多个资产的概要信息。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-assets/summarys`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --asset_ids.[N]
    required    array<string>    body    需要查询的资产ID。
```

## 请求示例

1. 执行 `hcloud MetaStudio ListAssetSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListAssetSummary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio ListAssetSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  asset_list.[N].asset_id
    string    资产ID。
  asset_list.[N].asset_name
    string    资产名称。
  asset_list.[N].asset_state
    string    资产状态。
    * CREATING：资产创建中，主文件尚未上传
    * FAILED：主文件上传失败
    * UNACTIVED：主文件上传成功，资产未激活，资产不可用于其他业务（用户可更新状态）
    * ACTIVED：主文件上传成功，资产激活，资产可用于其他业务（用户可更新状态）
    * DELETING：资产删除中，资产不可用，资产可恢复
    * DELETED：资产文件已删除，资产不可用，资产不可恢复
    * BLOCK: 资产被冻结，资产不可用，不可查看文件。
    * WAITING_DELETE：资产将被下线
  asset_list.[N].asset_type
    string    资产类型。
    公共资产类型：
    * VOICE_MODEL：音色模型（仅系统管理员可上传，普通租户仅可查询）
    * VIDEO：视频文件
    * IMAGE：图片文件
    * PPT：幻灯片文件
    * MUSIC: 音乐
    * AUDIO: 音频
    * COMMON_FILE：通用文件
    
    分身数字人资产：
    * HUMAN_MODEL_2D: 分身数字人模型
    * BUSINESS_CARD_TEMPLET: 数字人名片模板
  asset_list.[N].block_reason_code
    string    冻结原因编号。
  asset_list.[N].cover_url
    string    封面图片路径。
  asset_list.[N].thumbnail_url
    string    缩略图路径。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_list": [
    {
      "asset_id": "93769b5a-c8c6-4692-9c95-53933a1f0c93",
      "asset_name": "男教师",
      "asset_type": "HUMAN_MODEL_2D",
      "cover_url": "https://{endpoint}:443/05a8ae5925000fb72f83c0091083231a/ca40212e1cdb64ab5f74446bcddb8eb9/model/image/6dd0c018-7b8e-46aa-8a45-3075c161c500.png?AccessKeyId=F8DE4LGO7EOYY0CM9ERJ\u0026Expires=1657527524\u0026Signature=BWgSQpc4lMFFrtj2ae67fw679%2Bc%3D"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
