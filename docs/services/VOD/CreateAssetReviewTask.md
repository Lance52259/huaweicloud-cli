# CreateAssetReviewTask

对上传的媒资进行审核。审核后，可以调用[查询媒资详细信息](https://support.huaweicloud.com/api-vod/vod_04_0202.html)接口查看审核结果。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/asset/review`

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
    required    string    body    媒资ID
  --review.interval
    optional    integer    body    截图检测时间间隔，取值范围为[0,100]，该参数在请求参数中忽略。
  --review.politics
    optional    integer    body    鉴政内容检测置信度，取值范围为[0,100]，该参数在请求参数中忽略。 置信度越高，说明审核结果越可信。未开启或设置为0时，表示未进行此项检测。
  --review.porn
    optional    integer    body    鉴黄内容的检测置信度，取值范围为[0,100]，该参数在请求参数中忽略。 置信度越高，说明审核结果越可信。未开启或设置为0时，表示未进行此项检测。
  --review.template_id
    optional    string    body    审核模板ID。您可以在视频点播控制台配置审核模板后获取，具体请参见[审核设置](https://support.huaweicloud.com/usermanual-vod/vod_01_0057.html)。
  --review.terrorism
    optional    integer    body    鉴恐内容的检测置信度，取值范围为[0,100]，该参数在请求参数中忽略。 置信度越高，说明审核结果越可信。未开启或设置为0时，表示未进行此项检测。
```

## 请求示例

1. 执行 `hcloud VOD CreateAssetReviewTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD CreateAssetReviewTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_id": "value",
    "review": {
      "interval": 1,
      "politics": 1,
      "porn": 1,
      "template_id": "value",
      "terrorism": 1
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD CreateAssetReviewTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  asset_id
    string    媒资ID
  review.template_id
    string    审核模板ID。您可以在视频点播控制台配置审核模板后获取，具体请参见[审核设置](https://support.huaweicloud.com/usermanual-vod/vod_01_0057.html)。
  review.interval
    integer    截图检测时间间隔，取值范围为[0,100]，该参数在请求参数中忽略。
  review.politics
    integer    鉴政内容检测置信度，取值范围为[0,100]，该参数在请求参数中忽略。 置信度越高，说明审核结果越可信。未开启或设置为0时，表示未进行此项检测。
  review.terrorism
    integer    鉴恐内容的检测置信度，取值范围为[0,100]，该参数在请求参数中忽略。 置信度越高，说明审核结果越可信。未开启或设置为0时，表示未进行此项检测。
  review.porn
    integer    鉴黄内容的检测置信度，取值范围为[0,100]，该参数在请求参数中忽略。 置信度越高，说明审核结果越可信。未开启或设置为0时，表示未进行此项检测。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_id": "ede1391f8be15b4bcf99099c8d437c00",
  "review": {
    "interval": 5,
    "politics": 0,
    "porn": 1,
    "terrorism": 0
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10062",
  "error_msg": "Media asset or resource does not exist, please check."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
