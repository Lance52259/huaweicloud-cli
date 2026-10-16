# CreateAssetProcessTask

实现视频转码、截图、加密等处理。既可以同时启动多种操作，也可以只启动一种操作。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/asset/process`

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
  --auto_encrypt
    optional    integer    body    是否自动加密。
    
    取值如下：
    - 0：表示不加密。
    - 1：表示需要加密。
    
    默认值：0。
    
    加密与转码必须要一起进行，当需要加密时，转码参数不能为空，且转码输出格式必须要为HLS。
  --subtitle_id.[N]
    optional    array<integer>    body    字幕文件ID。
    
    >
    仅在[创建媒资](https://support.huaweicloud.com/api-vod/vod_04_0196.html)时，请求参数设置了“**subtitles**”时，该参数设置才生效。
  --template_group_name
    optional    string    body    转码模板组名称。
    若不为空，则使用指定的转码模板对上传的音视频进行转码，您可以在视频点播控制台配置转码模板，具体请参见[转码设置](https://support.huaweicloud.com/usermanual-vod/vod_01_0072.html)。
  --thumbnail.aspect_ratio
    optional    integer    body    纵横比，图像缩放方式。
    
    取值如下：
    - 0：自适应（保持原有宽高比）。
    - 1：16:9。
    
    默认值：0。
  --thumbnail.cover_position
    optional    integer    body    该值表示指定第几张截图作为封面。
    
    默认值：1。
  --thumbnail.dots.[N]
    optional    array<integer>    body    **type**取值为dots时必填。指定时间截图时的时间点数组。
  --thumbnail.format
    optional    integer    body    截图文件格式。
    
    取值如下：
    - 1：jpg。
    
    默认值：1 。
  --thumbnail.max_length
    optional    integer    body    截图最长边的尺寸。
    
    单位：像素。
    
    宽边尺寸按照该尺寸与原始视频像素等比缩放计算。
  --thumbnail.quantity
    optional    integer    body    **type**取值为quantity时必填。 按照指定张数，根据视频时长等分视频截图。
    取值范围：[1,10]之间的整数。
  --thumbnail.quantity_time
    optional    integer    body    **type**取值为quantity时选填。 按照指定时间间隔取指定张数截图。
    取值范围：[0,2147483647]之间的整数。
  --thumbnail.time
    optional    integer    body    根据时间间隔采样时的时间间隔值。单位：秒。
    **type**取值为time时。
    默认值：12
    取值范围：[0,100]之间的整数。
  --thumbnail.type
    optional    string    body    截图类型。
    
    取值如下：
    - time：每次进行截图的间隔时间。
    - dots: 按照指定的时间点截图。
    - quantity： 按照指定张数，根据视频时长等分视频截图。
```

## 请求示例

1. 执行 `hcloud VOD CreateAssetProcessTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD CreateAssetProcessTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_id": "value",
    "auto_encrypt": 1,
    "subtitle_id": [
      {}
    ],
    "template_group_name": "value",
    "thumbnail": {
      "aspect_ratio": 1,
      "cover_position": 1,
      "dots": [
        {}
      ],
      "format": 1,
      "max_length": 1,
      "quantity": 1,
      "quantity_time": 1,
      "time": 1,
      "type": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD CreateAssetProcessTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  asset_id
    string    媒资ID。
  thumbnail_task_id
    string    截图任务id，仅支持多截图场景会返回。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "asset_id": "b4f39691d66cc0ef75d62ee567146e11"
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
