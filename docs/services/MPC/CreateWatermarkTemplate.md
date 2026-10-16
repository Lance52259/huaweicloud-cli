# CreateWatermarkTemplate

自定义水印模板。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/template/watermark`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --x-vod-projectId
    optional    string    header    VOD调用MPC携带的客户projectId
  --base
    optional    string    body    水印叠加母体
    
    取值如下：
    - input ：水印叠加在输入片源上，转码输出后实际大小按图像等比例缩放
    - output ：水印叠加在转码输出文件上。
  --dx
    optional    string    body    水印图片起点相对输出视频顶点的水平偏移量。
    
    设置方法有如下两种：
    
    - 整数型：表示图片起点水平偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    - 小数型：表示图片起点相对于视频分辨率宽的水平偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
    
    示例：输出视频分辨率宽1920，设置“dx”为“0.1”，“referpos”为“TopRight”（右上角），则水印图片右上角到视频右顶点在水平方向上偏移距离为192。
  --dy
    optional    string    body    水印图片起点相对输出视频顶点的垂直偏移量。
    
    - 设置方法有如下两种：整数型：表示图片起点垂直偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    - 小数型：表示图片起点相对于视频分辨率高的垂直偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
    
    示例：输出视频分辨率高1080，设置“dy”为“0.1”，“referpos”为“TopRight”（右上角），则水印图片右上角到视频右顶点在垂直方向上的偏移距离为108。
  --error.code
    optional    string    body    错误码
  --error.msg
    optional    string    body    错误信息
  --height
    optional    string    body    水印图片高，值有两种形式：
    - 整数型代表水印图片高的像素值，范围[8，4096]，单位px。
    - 小数型代表相对输出视频分辨率高的比率，范围(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --image_process
    optional    string    body    图片水印处理方式，type设置为Image时有效。
    
    取值如下：
    
    - Original：只做简单缩放，不做其他处理。
    - Grayed：彩色图片变灰。
    - Transparent：透明化。
  --random_time_max
    optional    string    body    轮转间隔时间最大值，单位：秒
  --random_time_min
    optional    string    body    轮转间隔时间最小值，单位：秒
  --referpos
    optional    string    body    水印的位置。
    
    取值如下：
    - TopRight：右上角。
    - TopLeft：左上角。
    - BottomRight：右下角。
    - BottomLeft：左下角。
  --template_id
    optional    integer    body    水印模板ID
  --template_name
    optional    string    body    水印模板名称。
  --timeline_duration
    optional    string    body    水印持续时间，与“timeline_start”配合使用。
    
    取值范围：[数字，ToEND]。“ToEND”表示持续到视频结束。
    
    默认值：ToEND。
  --timeline_start
    optional    string    body    水印开始时间，与“timeline_duration”配合使用。
    
    取值范围：数字。
    
    单位：秒。
  --type
    optional    string    body    水印类型，当前只支持Image（图片水印）。后续根据需求再支持Text（文字水印）。
  --width
    optional    string    body    水印图片宽，值有两种形式：
    - 整数型代水印图片宽的像素值，范围[8，4096]，单位px。
    - 小数型代表相对输出视频分辨率宽的比率，范围(0,1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
```

## 请求示例

1. 执行 `hcloud MPC CreateWatermarkTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateWatermarkTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "base": "value",
    "dx": "value",
    "dy": "value",
    "error": {
      "code": "value",
      "msg": "value"
    },
    "height": "value",
    "image_process": "value",
    "random_time_max": "value",
    "random_time_min": "value",
    "referpos": "value",
    "template_id": 1,
    "template_name": "value",
    "timeline_duration": "value",
    "timeline_start": "value",
    "type": "value",
    "width": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC CreateWatermarkTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  template_id
    integer    水印模板Id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "template_id": 100211
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
