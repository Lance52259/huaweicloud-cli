# CreateWatermarkRule

创建水印规则接口，必须先创建水印模板

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/watermark/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必填，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必填，请求的发生时间。
  --domain
    required    string    body    域名
  --template_id
    required    string    body    水印模板ID，只包含数字字母中划线，创建模板时生成
  --app
    optional    string    body    APP名。须知：云直播场景是可选配置，媒体直播场景为必选配置。
  --channel_id
    optional    string    body    OTT场景使用，填对应频道的频ID
  --location.location
    optional    string    body    水印位置。
    
    包含如下选项：
    - TOPLEFT：左上
    - TOPRIGHT：右上
    - BOTTOMLEFT：左下
    - BOTTOMRIGHT：右下
    - RANDOM：随机模式，图片水印将随机在视频流的左上、右上、左下、右下四个位置展示。
  --location.x_offset
    optional    number    body    水印相对输出视频的水平偏移量。
    说明：值有两种形式：
    1）整数型代表偏移像素，范围[1，4096]，单位px。
    2）小数型代表水平偏移量与输出分辨率宽的比率，范围[0，1)
    百分比限制最多保留小数点后4位
  --location.y_offset
    optional    number    body    水印相对输出视频的垂直偏移量
    说明: 值有两种形式：
    1）整数型代表偏移像素，范围[1，4096]，单位px。
    2）小数型代表垂直偏移量与输出分辨率高的比率，范围[0，1)
    百分比限制最多保留小数点后4位
  --rule_name
    optional    string    body    水印规则名称，如果不填会使用默认名称。默认名称的构造规则为“域名:应用名:流名”，示例“example.com:live:stream”。
  --stream
    optional    string    body    流名OTT场景下，可以不填
  --transcode_template_name
    optional    string    body    OTT场景时，填频道对应的转码模板名称
```

## 请求示例

1. 执行 `hcloud Live CreateWatermarkRule/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live CreateWatermarkRule/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app": "value",
    "channel_id": "value",
    "domain": "value",
    "location": {
      "location": "value",
      "x_offset": 1,
      "y_offset": 1
    },
    "rule_name": "value",
    "stream": "value",
    "template_id": "value",
    "transcode_template_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live CreateWatermarkRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  rule_name
    string    水印规则名称，如果不填会使用默认名称。默认名称的构造规则为“域名:应用名:流名”，示例“example.com:live:stream”。
  template_id
    string    水印模板ID，只包含数字字母中划线，创建模板时生成
  domain
    string    域名
  app
    string    APP名。须知：云直播场景是可选配置，媒体直播场景为必选配置。
  stream
    string    流名OTT场景下，可以不填
  location.location
    string    水印位置。
    
    包含如下选项：
    - TOPLEFT：左上
    - TOPRIGHT：右上
    - BOTTOMLEFT：左下
    - BOTTOMRIGHT：右下
    - RANDOM：随机模式，图片水印将随机在视频流的左上、右上、左下、右下四个位置展示。
  location.x_offset
    number    水印相对输出视频的水平偏移量。
    说明：值有两种形式：
    1）整数型代表偏移像素，范围[1，4096]，单位px。
    2）小数型代表水平偏移量与输出分辨率宽的比率，范围[0，1)
    百分比限制最多保留小数点后4位
  location.y_offset
    number    水印相对输出视频的垂直偏移量
    说明: 值有两种形式：
    1）整数型代表偏移像素，范围[1，4096]，单位px。
    2）小数型代表垂直偏移量与输出分辨率高的比率，范围[0，1)
    百分比限制最多保留小数点后4位
  channel_id
    string    OTT场景使用，填对应频道的频ID
  transcode_template_name
    string    OTT场景时，填频道对应的转码模板名称
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app": "string",
  "domain": "string",
  "location": {
    "location": "string",
    "x_offset": 4096,
    "y_offset": 4096
  },
  "rule_name": "string",
  "stream": "string",
  "template_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
