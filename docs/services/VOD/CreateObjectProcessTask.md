# CreateObjectProcessTask

## 典型场景 ##
  视频处理。

## 接口功能 ##
  工作流方式视频处理

## 接口约束 ##
  无。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/asset/customization/process`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --input.bucket
    required    string    body    OBS的bucket名称
  --input.object
    required    string    body    OBS对象路径
  --output.bucket
    required    string    body    OBS的bucket名称
  --output.object
    required    string    body    OBS对象路径
  --callback_url
    optional    string    body    回调url
  --image_sprite_task.[N].column_count
    optional    integer    body    雪碧图中小图的列数，行数*列数不得超过 100。
  --image_sprite_task.[N].fill_type
    optional    string    body    填充方式，当视频流配置宽高参数与原始视频的宽高比不一致时，对转码的处理方式，即为“填充”。可选填充方式：
    - stretch：拉伸，对每一帧进行拉伸，填满整个画面，可能导致转码后的视频被“压扁“或者“拉长“；
    - black：留黑，保持视频宽高比不变，边缘剩余部分使用黑色填充。
    - white：留白，保持视频宽高比不变，边缘剩余部分使用白色填充。
  --image_sprite_task.[N].format
    optional    string    body    图片格式，取值为 jpg、png。默认为 jpg。
  --image_sprite_task.[N].height
    optional    integer    body    雪碧图中小图的高度（或短边）的最大值，取值范围：0 和 [96, 4096]，单位：px。
    - 当 width、height 均为 0，则分辨率同源；
    - 当 width 为 0，height 非 0，则 width 按比例缩放；
    - 当 width 非 0，height 为 0，则 height 按比例缩放；
    - 当 width、height 均非 0，则分辨率按用户指定。
  --image_sprite_task.[N].output.bucket
    optional    string    body    OBS的bucket名称
  --image_sprite_task.[N].output.object
    optional    string    body    OBS对象路径
  --image_sprite_task.[N].output.region
    optional    string    body    桶所在区域
  --image_sprite_task.[N].output_object_name
    optional    string    body    截取雪碧图后，雪碧图图片文件的输出文件名，如果不填，则默认为：{inputName}_imageSprite_{雪碧图id}_{number}.{format}.{雪碧图id}和{number}从0开始递增
  --image_sprite_task.[N].resolution_adaptive
    optional    string    body    分辨率自适应，可选值：
    - open：开启，此时，Width 代表视频的长边，Height 表示视频的短边；
    - close：关闭，此时，Width 代表视频的宽度，Height 表示视频的高度。
  --image_sprite_task.[N].row_count
    optional    integer    body    雪碧图中小图的行数，行数*列数不得超过 100。
  --image_sprite_task.[N].sample_interval
    optional    integer    body    采样间隔。
    -当 sample_type 为 PERCENT 时，指定采样间隔的百分比，(0<sample_interval<=100)。
    -当 sample_type 为 TIME 时，指定采样间隔的时间，单位为秒(>0)。
  --image_sprite_task.[N].sample_type
    optional    string    body    采样类型，取值：
    - PERCENT：按百分比
    - TIME：按时间间隔
  --image_sprite_task.[N].webvtt_object_name
    optional    string    body    截取雪碧图后，Web VTT 文件的输出路径，只能为相对路径。如果不填，则默认为相对路径：{inputName}_imageSprite_{雪碧图_id}.vtt
  --image_sprite_task.[N].width
    optional    integer    body    雪碧图中小图的宽度（或长边）的最大值，取值范围：0 和 [96, 4096]，单位：px。
    - 当 width、height 均为 0，则分辨率同源；
    - 当 width 为 0，Height 非 0，则 Width 按比例缩放；
    - 当 width 非 0，Height 为 0，则 Height 按比例缩放；
    - 当 width、Height 均非 0，则分辨率按用户指定
  --input.region
    optional    string    body    桶所在区域
  --output.region
    optional    string    body    桶所在区域
  --session_context
    optional    string    body    自定义上下文，回调时会回调给用户，透传信息
  --thumbnail_task.[N].dots.[N]
    optional    array<integer>    body    指定时间截图的时间点数组
    例如输入[1,3,5]，分别截取视频第1秒、第3秒、第5秒位置的图像帧
    最多支持10个时间点
  --thumbnail_task.[N].fill_type
    optional    string    body    填充方式，当视频流配置宽高参数与原始视频的宽高比不一致时，对转码的处理方式，即为“填充”。可选填充方式：
    - stretch：拉伸，对每一帧进行拉伸，填满整个画面，可能导致转码后的视频被“压扁“或者“拉长“；
    - black：留黑，保持视频宽高比不变，边缘剩余部分使用黑色填充。
    - white：留白，保持视频宽高比不变，边缘剩余部分使用白色填充。
  --thumbnail_task.[N].format
    optional    string    body    截图文件格式
    取值如下：jpg、png
  --thumbnail_task.[N].height
    optional    integer    body    图片高度
    取值范围：
    - [96,2160]
    - 0：自适应，保持原有宽高
    单位：px
  --thumbnail_task.[N].output.bucket
    optional    string    body    OBS的bucket名称
  --thumbnail_task.[N].output.object
    optional    string    body    OBS对象路径
  --thumbnail_task.[N].output.region
    optional    string    body    桶所在区域
  --thumbnail_task.[N].output_filename
    optional    string    body    截图输出文件名。
    - 如果只抽一张图（即：按DOTS方式，指定1个时间点）则按该指定文件名输出图片。
    - 如果抽多张图（即：按DOTS方式指定多个时间点或按TIME间隔截图）则输出图片名在该指定文件名基础上在增加时间点（示例：output_filename_10.jpg）。
    - 如果按照PERCENT截图则按照output_filename_0.jpg,output_filename_1.jpg顺序命名
  --thumbnail_task.[N].percent
    optional    integer    body    根据视频时长百分比间隔采样时的百分比值。
  --thumbnail_task.[N].type
    optional    string    body    采样类型。
    取值如下：
    PERCENT：根据视频时长百分比间隔采样时的百分比值。
    DOTS：指定时间点截图。选择同步截图时，需指定此类型。
  --thumbnail_task.[N].width
    optional    integer    body    图片宽度
    取值范围：
    - [96,3840]
    - 0：自适应，保持原有宽高
    单位：px
  --transcode_task.[N].output.bucket
    optional    string    body    OBS的bucket名称
  --transcode_task.[N].output.object
    optional    string    body    OBS对象路径
  --transcode_task.[N].output.region
    optional    string    body    桶所在区域
  --transcode_task.[N].output_name
    optional    string    body    转码输出文件名
  --transcode_task.[N].trans_template_id
    optional    string    body    转码模板ID
  --video_process.hls_init_count
    optional    integer    body    需要单独设置时长的HLS起始分片数量。
    取值范围：[0,10]，默认值为：0
    与hls_init_interval配合使用，设置前面hls_init_count个HLS分片时长。为0表示不单独配置时长。
  --video_process.hls_init_interval
    optional    integer    body    表示前面hls_init_count个HLS分片的时长。
    取值范围：[2,10] ，默认值为：5
    hls_init_count不为0时，该字段才起作用。
  --watermarks.[N].image_watermark.dx
    optional    string    body    水印图片起点相对输出视频顶点的水平偏移量。
    设置方法有如下两种：
    整数型：表示图片起点水平偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    小数型：表示图片起点相对于视频分辨率宽的水平偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --watermarks.[N].image_watermark.dy
    optional    string    body    水印图片起点相对输出视频顶点的垂直偏移量。
    设置方法有如下两种：
    整数型：表示图片起点水平偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    小数型：表示图片起点相对于视频分辨率宽的水平偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --watermarks.[N].image_watermark.height
    optional    string    body    水印图片高，值有两种形式：
    整数型代表水印图片高的像素值，范围[8，4096]，单位px。
    小数型代表相对输出视频分辨率高的比率，范围(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --watermarks.[N].image_watermark.random_time_max
    optional    number    body    随机时间最大值，单位：秒
  --watermarks.[N].image_watermark.random_time_min
    optional    number    body    随机时间最小值，单位：秒
  --watermarks.[N].image_watermark.referpos
    optional    string    body    水印的位置。
    取值如下：
    TopRight：右上角。
    TopLeft：左上角。
    BottomRight：右下角。
    BottomLeft：左下角。
    ClockWise：顺时针
    AntiClockWise：逆时针
    Random：随机跳转
  --watermarks.[N].image_watermark.timeline_duration
    optional    string    body    水印持续时间，与“timeline_start”配合使用。
    取值范围：[数字，ToEND]。“ToEND”表示持续到视频结束。
    默认值：ToEND。
  --watermarks.[N].image_watermark.timeline_start
    optional    string    body    水印开始时间，与“timeline_duration”配合使用。
  --watermarks.[N].image_watermark.width
    optional    string    body    水印图片宽，值有两种形式：
    整数型代水印图片宽的像素值，范围[8，4096]，单位px。
    小数型代表相对输出视频分辨率宽的比率，范围(0,1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --watermarks.[N].input.bucket
    optional    string    body    OBS的bucket名称
  --watermarks.[N].input.object
    optional    string    body    OBS对象路径
  --watermarks.[N].input.region
    optional    string    body    桶所在区域
  --watermarks.[N].svg_context
    optional    string    body    svg水印的内容
  --watermarks.[N].svg_watermark.dx
    optional    string    body    水印图片起点相对输出视频顶点的水平偏移量。
    设置方法有如下两种：
    整数型：表示图片起点水平偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    小数型：表示图片起点相对于视频分辨率宽的水平偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --watermarks.[N].svg_watermark.dy
    optional    string    body    水印图片起点相对输出视频顶点的垂直偏移量。
    设置方法有如下两种：
    整数型：表示图片起点水平偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    小数型：表示图片起点相对于视频分辨率宽的水平偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --watermarks.[N].svg_watermark.height
    optional    string    body    水印图片高，值有两种形式：
    整数型代表水印图片高的像素值，范围[8，4096]，单位px。
    小数型代表相对输出视频分辨率高的比率，范围(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --watermarks.[N].svg_watermark.random_time_max
    optional    number    body    随机时间最大值，单位：秒
  --watermarks.[N].svg_watermark.random_time_min
    optional    number    body    随机时间最小值，单位：秒
  --watermarks.[N].svg_watermark.referpos
    optional    string    body    水印的位置。
    取值如下：
    TopRight：右上角。
    TopLeft：左上角。
    BottomRight：右下角。
    BottomLeft：左下角。
    ClockWise：顺时针
    AntiClockWise：逆时针
    Random：随机跳转
  --watermarks.[N].svg_watermark.timeline_duration
    optional    string    body    水印持续时间，与“timeline_start”配合使用。
    取值范围：[数字，ToEND]。“ToEND”表示持续到视频结束。
    默认值：ToEND。
  --watermarks.[N].svg_watermark.timeline_start
    optional    string    body    水印开始时间，与“timeline_duration”配合使用。
  --watermarks.[N].svg_watermark.width
    optional    string    body    水印图片宽，值有两种形式：
    整数型代水印图片宽的像素值，范围[8，4096]，单位px。
    小数型代表相对输出视频分辨率宽的比率，范围(0,1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --watermarks.[N].template_id
    optional    string    body    水印模板ID
  --watermarks.[N].text_context
    optional    string    body    文字水印内容，内容需做Base64编码，若类型为文字水印 (type字段为Text)，则此配置项不能为空
  --watermarks.[N].text_watermark.dx
    optional    string    body    水印图片起点相对输出视频顶点的水平偏移量。
    设置方法有如下两种：
    整数型：表示图片起点水平偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    小数型：表示图片起点相对于视频分辨率宽的水平偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --watermarks.[N].text_watermark.dy
    optional    string    body    水印图片起点相对输出视频顶点的垂直偏移量。
    设置方法有如下两种：
    整数型：表示图片起点水平偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    小数型：表示图片起点相对于视频分辨率宽的水平偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --watermarks.[N].text_watermark.font_color
    optional    string    body    字体颜色。
    目前颜色支持 black，blue，white，green，red，yellow，brown，gold，pink，orange，purple。
  --watermarks.[N].text_watermark.font_name
    optional    string    body    字体，当前支持fzyouh、msyh、douyu_zgt
  --watermarks.[N].text_watermark.font_size
    optional    integer    body    字体大小。
    取值范围：[4, 120]
  --watermarks.[N].text_watermark.random_time_max
    optional    number    body    随机时间最大值，单位：秒
  --watermarks.[N].text_watermark.random_time_min
    optional    number    body    随机时间最小值，单位：秒
  --watermarks.[N].text_watermark.referpos
    optional    string    body    水印的位置。
    取值如下：
    TopRight：右上角。
    TopLeft：左上角。
    BottomRight：右下角。
    BottomLeft：左下角。
    ClockWise：顺时针
    AntiClockWise：逆时针
    Random：随机跳转
  --watermarks.[N].text_watermark.timeline_duration
    optional    string    body    水印持续时间，与“timeline_start”配合使用。
    取值范围：[数字，ToEND]。“ToEND”表示持续到视频结束。
    默认值：ToEND。
  --watermarks.[N].text_watermark.timeline_start
    optional    string    body    水印开始时间，与“timeline_duration”配合使用。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VOD CreateObjectProcessTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD CreateObjectProcessTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "callback_url": "string",
    "image_sprite_task": [
      {
        "column_count": 0,
        "fill_type": "stretch",
        "format": "jpg",
        "height": 0,
        "output": {
          "bucket": "string",
          "object": "string",
          "region": "string"
        },
        "output_object_name": "string",
        "resolution_adaptive": "open",
        "row_count": 0,
        "sample_interval": 0,
        "sample_type": "PERCENT",
        "webvtt_object_name": "string",
        "width": 0
      }
    ],
    "input": {
      "bucket": "string",
      "object": "string",
      "region": "string"
    },
    "output": {
      "bucket": "string",
      "object": "string",
      "region": "string"
    },
    "session_context": "string",
    "thumbnail_task": [
      {
        "dots": [
          {}
        ],
        "fill_type": "stretch",
        "format": "jpg",
        "height": 0,
        "output": {
          "bucket": "string",
          "object": "string",
          "region": "string"
        },
        "output_filename": "string",
        "percent": 0,
        "type": "PERCENT",
        "width": 0
      }
    ],
    "transcode_task": [
      {
        "output": {
          "bucket": "string",
          "object": "string",
          "region": "string"
        },
        "output_name": "string",
        "trans_template_id": "string"
      }
    ],
    "video_process": {
      "hls_init_count": 0,
      "hls_init_interval": 0
    },
    "watermarks": [
      {
        "image_watermark": {
          "dx": "string",
          "dy": "string",
          "height": "string",
          "random_time_max": 0,
          "random_time_min": 0,
          "referpos": "string",
          "timeline_duration": "string",
          "timeline_start": "string",
          "width": "string"
        },
        "input": {
          "bucket": "string",
          "object": "string",
          "region": "string"
        },
        "svg_context": "string",
        "svg_watermark": {
          "dx": "string",
          "dy": "string",
          "height": "string",
          "random_time_max": 0,
          "random_time_min": 0,
          "referpos": "string",
          "timeline_duration": "string",
          "timeline_start": "string",
          "width": "string"
        },
        "template_id": "string",
        "text_context": "string",
        "text_watermark": {
          "dx": "string",
          "dy": "string",
          "font_color": "string",
          "font_name": "string",
          "font_size": 0,
          "random_time_max": 0,
          "random_time_min": 0,
          "referpos": "string",
          "timeline_duration": "string",
          "timeline_start": "string"
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VOD CreateObjectProcessTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    转码工作流任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "objectProcess-027e1df0b9114ffc87c6761116a7098e"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
