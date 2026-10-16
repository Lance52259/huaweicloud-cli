# UpdateWatermarkTemplate

修改水印模板接口，修改后实时生效

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/watermark/templates/{{id}}`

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
  --id
    required    string    path    模板ID，在创建成功后返回
  --name
    required    string    body    水印模板名称
  --description
    optional    string    body    模板注释
  --height
    optional    number    body    水印图片高，值有两种形式：
    1）整数型代表水印图片高的像素值，范围0或[8，4096]，单位px。
    2）小数型代表相对输出视频分辨率高的比率，范围[0，1)
    建议宽高只设置一项，另外一项会自适应缩放，避免变形。宽高全部设置为0表示水印图片原始宽高
    百分比限制最多保留小数点后4位，width和height 只支持同时为像素或是百分比，不支持一个像素，一个百分比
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
  --picture_url
    optional    string    body    图片下载路径
    校验规则：图片URL长度大于0，最大长度2048，能够正常按URL格式解析，必须是 http 或 https 协议。（OTT 场景限制只支持https）
    图片格式: .png/.jpg/.PNG/.JPG结尾
  --scene
    optional    string    body    业务属性，cloud_live：云直播，默认值；media_live：媒体直播，不支持修改
  --text.font
    optional    string    body    字体，缺省值 空，可选值：harmonyRegular（鸿蒙）、douyu2.0（斗鱼追光体）
  --text.font_color
    optional    string    body    参数校验：首位为#、除#外为6位或8位，每位字符由 0-9、a~f、A~F 组成【务必校验，错误时转码默认白色】
  --text.font_size
    optional    integer    body    字体大小
  --text.format
    optional    string    body    水印文字内容，必填 字幕内容1-64
    type为1或2时必填，type为0时非必填
  --text.location.location
    optional    string    body    水印位置。
    
    包含如下选项：
    - TOPLEFT：左上
    - TOPRIGHT：右上
    - BOTTOMLEFT：左下
    - BOTTOMRIGHT：右下
    - RANDOM：随机模式，图片水印将随机在视频流的左上、右上、左下、右下四个位置展示。
  --text.location.x_offset
    optional    number    body    水印相对输出视频的水平偏移量。
    说明：值有两种形式：
    1）整数型代表偏移像素，范围[1，4096]，单位px。
    2）小数型代表水平偏移量与输出分辨率宽的比率，范围[0，1)
    百分比限制最多保留小数点后4位
  --text.location.y_offset
    optional    number    body    水印相对输出视频的垂直偏移量
    说明: 值有两种形式：
    1）整数型代表偏移像素，范围[1，4096]，单位px。
    2）小数型代表垂直偏移量与输出分辨率高的比率，范围[0，1)
    百分比限制最多保留小数点后4位
  --text.shadow_color
    optional    string    body    缺省值 none，参数校验：首位为#、除#外为6位或8位，每位字符由 0-9、a~f、A~F 组成【务必校验，错误时转码默认黑色】
  --text.time_zone
    optional    string    body    时区，【取值参考 UTC-1200 至 UTC+1200，前三位UTC，第四位+或-，五六位表示小时，七八位固定00】
  --type
    optional    integer    body    水印类型，0图片，1文字,2图文共存
  --width
    optional    number    body    1）整数型代表水印图片宽的像素值，范围0或[8，4096]，单位px。
    2）小数型代表相对输出视频分辨率宽的比率，范围[0,1)
    建议宽高只设置一项，另外一项会自适应缩放，避免变形。宽高全部设置为0表示水印图片原始宽高
    百分比限制最多保留小数点后4位，width和height 只支持同时为像素或是百分比，不支持一个像素，一个百分比
```

## 请求示例

1. 执行 `hcloud Live UpdateWatermarkTemplate/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live UpdateWatermarkTemplate/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "height": 1,
    "location": {
      "location": "value",
      "x_offset": 1,
      "y_offset": 1
    },
    "name": "value",
    "picture_url": "value",
    "scene": "value",
    "text": {
      "font": "value",
      "font_color": "value",
      "font_size": 1,
      "format": "value",
      "location": {
        "location": "value",
        "x_offset": 1,
        "y_offset": 1
      },
      "shadow_color": "value",
      "time_zone": "value"
    },
    "type": 1,
    "width": 1
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Live UpdateWatermarkTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    水印模板名称
  type
    integer    水印类型，0图片，1文字,2图文共存
  description
    string    模板注释
  picture_url
    string    图片下载路径
    校验规则：图片URL长度大于0，最大长度2048，能够正常按URL格式解析，必须是 http 或 https 协议。（OTT 场景限制只支持https）
    图片格式: .png/.jpg/.PNG/.JPG结尾
  width
    number    1）整数型代表水印图片宽的像素值，范围0或[8，4096]，单位px。
    2）小数型代表相对输出视频分辨率宽的比率，范围[0,1)
    建议宽高只设置一项，另外一项会自适应缩放，避免变形。宽高全部设置为0表示水印图片原始宽高
    百分比限制最多保留小数点后4位，width和height 只支持同时为像素或是百分比，不支持一个像素，一个百分比
  height
    number    水印图片高，值有两种形式：
    1）整数型代表水印图片高的像素值，范围0或[8，4096]，单位px。
    2）小数型代表相对输出视频分辨率高的比率，范围[0，1)
    建议宽高只设置一项，另外一项会自适应缩放，避免变形。宽高全部设置为0表示水印图片原始宽高
    百分比限制最多保留小数点后4位，width和height 只支持同时为像素或是百分比，不支持一个像素，一个百分比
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
  text.format
    string    水印文字内容，必填 字幕内容1-64
    type为1或2时必填，type为0时非必填
  text.font_color
    string    参数校验：首位为#、除#外为6位或8位，每位字符由 0-9、a~f、A~F 组成【务必校验，错误时转码默认白色】
  text.font_size
    integer    字体大小
  text.font
    string    字体，缺省值 空，可选值：harmonyRegular（鸿蒙）、douyu2.0（斗鱼追光体）
  text.time_zone
    string    时区，【取值参考 UTC-1200 至 UTC+1200，前三位UTC，第四位+或-，五六位表示小时，七八位固定00】
  text.shadow_color
    string    缺省值 none，参数校验：首位为#、除#外为6位或8位，每位字符由 0-9、a~f、A~F 组成【务必校验，错误时转码默认黑色】
  text.location.location
    string    水印位置。
    
    包含如下选项：
    - TOPLEFT：左上
    - TOPRIGHT：右上
    - BOTTOMLEFT：左下
    - BOTTOMRIGHT：右下
    - RANDOM：随机模式，图片水印将随机在视频流的左上、右上、左下、右下四个位置展示。
  text.location.x_offset
    number    水印相对输出视频的水平偏移量。
    说明：值有两种形式：
    1）整数型代表偏移像素，范围[1，4096]，单位px。
    2）小数型代表水平偏移量与输出分辨率宽的比率，范围[0，1)
    百分比限制最多保留小数点后4位
  text.location.y_offset
    number    水印相对输出视频的垂直偏移量
    说明: 值有两种形式：
    1）整数型代表偏移像素，范围[1，4096]，单位px。
    2）小数型代表垂直偏移量与输出分辨率高的比率，范围[0，1)
    百分比限制最多保留小数点后4位
  scene
    string    业务属性，cloud_live：云直播，默认值；media_live：媒体直播，不支持修改
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "string",
  "height": 4096,
  "location": {
    "location": "string",
    "x_offset": 4096,
    "y_offset": 4096
  },
  "name": "string",
  "picture_url": "string",
  "type": 1,
  "width": 4096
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
