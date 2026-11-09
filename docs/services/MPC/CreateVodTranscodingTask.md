# CreateVodTranscodingTask

## 典型场景 ##
  接受来自于点播的转码请求。

## 接口功能 ##
  接受来自于点播的转码请求。

## 接口约束 ##
  无。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/vod/transcodings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --encryption.hls_encrypt.algorithm
    optional    string    body    加密算法。
    - AES-128-CTR
    - AES-128-CBC
    - SM4CBC
    
    默认值：AES-128-CTR
  --encryption.hls_encrypt.iv
    optional    string    body    初始向量，base64binary，随机数
  --encryption.hls_encrypt.key
    optional    string    body    内容加密秘钥
  --encryption.hls_encrypt.url
    optional    string    body    秘钥获取服务的地址
  --encryption.multidrm.content_id
    optional    string    body    唯一标识
  --encryption.multidrm.drm_list.[N]
    optional    array<string>    body    HLS视频加密控制参数。
    
    取值如下：
    - PLAYREADY
    - CHINA_DRM
    - WIDEVINE
  --encryption.multidrm.emi
    optional    integer    body    定义加密方式。
    
    取值如下：
    - 16418(AES-128,CBC)
    - 16420(AES-128,CTR)
    - 16422(SM4CBC)
  --encryption.multidrm.encrypt_audio
    optional    integer    body    音频加密开关。
    
    取值如下：
    - 0：标识音频不加密。
    - 1：标识音频加密。
    
    默认值：0。
    该参数只对dash有效。
  --encryption.multidrm.streaming_mode
    optional    string    body    定义数据流的类型，取值为DASH或HLS
  --encryption.preview_duration
    optional    integer    body    加密预览时长, 单位秒(S), 0 - preview_duration之间的内容不加密
  --important
    optional    boolean    body    是否重要任务
  --input.bucket
    optional    string    body    OBS的bucket名称。
  --input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --output.bucket
    optional    string    body    OBS的bucket名称。
  --output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --output.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --output.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --projectId
    optional    string    body    租户Id
  --reportUrl
    optional    string    body    通知地址
  --subtitle.input.bucket
    optional    string    body    OBS的bucket名称。
  --subtitle.input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --subtitle.input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --subtitle.input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --subtitle.inputs.[N].input.bucket
    optional    string    body    OBS的bucket名称。
  --subtitle.inputs.[N].input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --subtitle.inputs.[N].input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --subtitle.inputs.[N].input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --subtitle.inputs.[N].language
    optional    string    body    语言标签。
  --subtitle.subtitle_type
    optional    integer    body    字幕类型。取值如下：
    
    - 0，表示不输出字幕
    - 1，表示外部字幕文件嵌入视频流
    - 2，表示输出WebVTT格式字幕
  --thumbnail.out.bucket
    optional    string    body    OBS的bucket名称。
  --thumbnail.out.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --thumbnail.out.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --thumbnail.out.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --thumbnail.params.amount
    optional    integer    body    黑点比例大于等于此值认为是黑帧。
  --thumbnail.params.aspect_ratio
    optional    integer    body    纵横比。
  --thumbnail.params.dots.[N]
    optional    array<integer>    body    指定时间截图时的时间点数组，最多支持10个。
  --thumbnail.params.dots_ms.[N]
    optional    array<integer>    body    同步截图下，指定时间截图的时间点数组，单位毫秒
    
    例如输入[1000]，截取视频第1000毫秒位置的图像帧，仅支持一个时间点
  --thumbnail.params.duration
    optional    integer    body    采样类型为“TIME”模式的持续时间，和“time”、“start_time”配合使用，表示从视频文件的第“start_time”开始，持续时间为“duration”，每间隔“time”生成一张截图。
    取值范围：[数字，ToEND]。“ToEND”表示持续到视频结束。
    
    默认值： ToEND。
    
    单位：秒。
    > “duration”必须大于等0，若设置为0，则截图持续时间从“start_time”到视频结束。
  --thumbnail.params.format
    optional    integer    body    截图文件格式。
    
    取值如下：
    
    1：表示jpg格式
  --thumbnail.params.frame_type
    optional    string    body    截图的帧类型
  --thumbnail.params.height
    optional    integer    body    图片高度
    
    取值范围：(96,2160]
    
    单位：px
  --thumbnail.params.max_length
    optional    integer    body    截图最长边的尺寸。宽边尺寸按照该尺寸与原始视频像素等比缩放计算。
    
    
    取值范围：[240,3840]
    
    默认值：480
    
    单位：像素
    
    >
    该参数和width/height选择使用，以width/height优先，若width/height都不等于0，则图片尺寸按width/height得出；反之，则图片尺寸按
    max_length 得出。
    
    > 若该参数和width/height都未选择，则按源片源宽高输出截图
  --thumbnail.params.output_filename
    optional    string    body    截图输出文件名。
    
    - 如果只抽一张图（即：按DOTS方式，指定1个时间点）则按该指定文件名输出图片。
    
    - 如果抽多张图（即：按DOTS方式指定多个时间点或按TIME间隔截图）则输出图片名在该指定文件名基础上在增加时间点（示例：output_filename_10.jpg）。
    
    - 如果指定了压缩抽帧图片生成tar包，则tar包按该指定文件名输出。
  --thumbnail.params.start_time
    optional    integer    body    采样类型为“TIME”模式的开始时间，和“time”配合使用。
    
    默认值：0。
    
    单位：秒。
  --thumbnail.params.threshold
    optional    integer    body    像素值小于此值认为是黑点。
  --thumbnail.params.time
    optional    integer    body    采样截图的时间间隔值。
    
    默认值：12。
    
    单位：秒
  --thumbnail.params.type
    optional    string    body    采样类型。
    
    取值如下：
    - "TIME"：根据时间间隔采样截图。
    - "DOTS"：指定时间点截图。选择同步截图时，需指定此类型。
    - "DOTS_MS"：同步截图指定时间点毫秒值。
    
    默认值："TIME"
  --thumbnail.params.width
    optional    integer    body    图片宽度
    
    取值范围：(96,3840]
    
    单位：px
  --thumbnail.tar
    optional    integer    body    是否压缩抽帧图片生成tar包
    - 0：表示压缩
    - 1：表示不压缩
  --trans_template_id.[N]
    optional    array<integer>    body    转码模板Id
  --transcodingId
    optional    string    body    vod转码任务Id
  --watermarks.[N].image_watermark.base
    optional    string    body    水印叠加母体
    
    取值如下：
    - input ：水印叠加在输入片源上，转码输出后实际大小按图像等比例缩放
    - output ：水印叠加在转码输出文件上。
  --watermarks.[N].image_watermark.dx
    optional    string    body    水印图片起点相对输出视频顶点的水平偏移量。
    
    设置方法有如下两种：
    
    - 整数型：表示图片起点水平偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    - 小数型：表示图片起点相对于视频分辨率宽的水平偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
    
    示例：输出视频分辨率宽1920，设置“dx”为“0.1”，“referpos”为“TopRight”（右上角），则水印图片右上角到视频右顶点在水平方向上偏移距离为192。
  --watermarks.[N].image_watermark.dy
    optional    string    body    水印图片起点相对输出视频顶点的垂直偏移量。
    
    - 设置方法有如下两种：整数型：表示图片起点垂直偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    - 小数型：表示图片起点相对于视频分辨率高的垂直偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
    
    示例：输出视频分辨率高1080，设置“dy”为“0.1”，“referpos”为“TopRight”（右上角），则水印图片右上角到视频右顶点在垂直方向上的偏移距离为108。
  --watermarks.[N].image_watermark.height
    optional    string    body    水印图片高，值有两种形式：
    - 整数型代表水印图片高的像素值，范围[8，4096]，单位px。
    - 小数型代表相对输出视频分辨率高的比率，范围(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --watermarks.[N].image_watermark.image_process
    optional    string    body    图片水印处理方式，type设置为Image时有效。
    
    取值如下：
    
    - Original：只做简单缩放，不做其他处理。
    - Grayed：彩色图片变灰。
    - Transparent：透明化。
  --watermarks.[N].image_watermark.random_time_max
    optional    string    body    轮转间隔时间最大值，单位：秒
  --watermarks.[N].image_watermark.random_time_min
    optional    string    body    轮转间隔时间最小值，单位：秒
  --watermarks.[N].image_watermark.referpos
    optional    string    body    水印的位置。
    
    取值如下：
    - TopRight：右上角。
    - TopLeft：左上角。
    - BottomRight：右下角。
    - BottomLeft：左下角。
  --watermarks.[N].image_watermark.timeline_duration
    optional    string    body    水印持续时间，与“timeline_start”配合使用。
    
    取值范围：[数字，ToEND]。“ToEND”表示持续到视频结束。
    
    默认值：ToEND。
  --watermarks.[N].image_watermark.timeline_start
    optional    string    body    水印开始时间，与“timeline_duration”配合使用。
    
    取值范围：数字。
    
    单位：秒。
  --watermarks.[N].image_watermark.width
    optional    string    body    水印图片宽，值有两种形式：
    - 整数型代水印图片宽的像素值，范围[8，4096]，单位px。
    - 小数型代表相对输出视频分辨率宽的比率，范围(0,1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --watermarks.[N].input.bucket
    optional    string    body    OBS的bucket名称。
  --watermarks.[N].input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --watermarks.[N].input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --watermarks.[N].input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --watermarks.[N].template_id
    optional    string    body    水印模板。可通过新建水印模板接口创建水印模板。
  --watermarks.[N].text_context
    optional    string    body    文字水印内容，内容需做Base64编码，若类型为文字水印 (type字段为Text)，则此配置项不能为空
    
    示例：若想添加文字水印“测试文字水印”，那么Content的值为：5rWL6K+V5paH5a2X5rC05Y2w
  --watermarks.[N].text_watermark.base
    optional    string    body    水印叠加母体
    取值如下：
    - input：水印叠加在输入片源上，转码输出后实际大小按图像等比例缩放
    - output：水印叠加在转码输出文件上。
    默认值：input
  --watermarks.[N].text_watermark.dx
    optional    string    body    水印图片起点相对输出视频顶点的水平偏移量。
    
    设置方法有如下两种：
    
    - 整数型：表示图片起点水平偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    - 小数型：表示图片起点相对于视频分辨率宽的水平偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
    
    示例：输出视频分辨率宽1920，设置“dx”为“0.1”，“referpos”为“TopRight”（右上角），则水印图片右上角到视频右顶点在水平方向上偏移距离为192。
  --watermarks.[N].text_watermark.dy
    optional    string    body    水印图片起点相对输出视频顶点的垂直偏移量。
    
    - 设置方法有如下两种：整数型：表示图片起点垂直偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    - 小数型：表示图片起点相对于视频分辨率高的垂直偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
    
    示例：输出视频分辨率高1080，设置“dy”为“0.1”，“referpos”为“TopRight”（右上角），则水印图片右上角到视频右顶点在垂直方向上的偏移距离为108。
  --watermarks.[N].text_watermark.font_color
    optional    string    body    字体颜色。
    目前颜色支持 black，blue，white，green，red，yellow，brown，gold，pink，orange，purple。
  --watermarks.[N].text_watermark.font_name
    optional    string    body    字体，当前支持fzyouh
  --watermarks.[N].text_watermark.font_size
    optional    integer    body    字体大小。
    
    取值范围：[4, 120]
  --watermarks.[N].text_watermark.random_time_max
    optional    string    body    轮转间隔时间最大值，单位：秒
  --watermarks.[N].text_watermark.random_time_min
    optional    string    body    轮转间隔时间最小值，单位：秒
  --watermarks.[N].text_watermark.referpos
    optional    string    body    水印的位置。
    
    取值如下：
    - TopRight：右上角。
    - TopLeft：左上角。
    - BottomRight：右下角。
    - BottomLeft：左下角。
  --watermarks.[N].text_watermark.timeline_duration
    optional    string    body    水印持续时间，与“timeline_start”配合使用。
    
    取值范围：[数字，ToEND]。“ToEND”表示持续到视频结束。
    
    默认值：ToEND。
  --watermarks.[N].text_watermark.timeline_start
    optional    string    body    水印开始时间，与“timeline_duration”配合使用。
    
    取值范围：数字。
    
    单位：秒。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MPC CreateVodTranscodingTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateVodTranscodingTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "encryption": {
      "hls_encrypt": {
        "algorithm": "string",
        "iv": "string",
        "key": "string",
        "url": "string"
      },
      "multidrm": {
        "content_id": "string",
        "drm_list": [
          {}
        ],
        "emi": 0,
        "encrypt_audio": 0,
        "streaming_mode": "DASH"
      },
      "preview_duration": 0
    },
    "important": true,
    "input": {
      "bucket": "string",
      "file_name": "string",
      "location": "string",
      "object": "string"
    },
    "output": {
      "bucket": "string",
      "file_name": "string",
      "location": "string",
      "object": "string"
    },
    "projectId": "string",
    "reportUrl": "string",
    "subtitle": {
      "input": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "inputs": [
        {
          "input": {
            "bucket": "string",
            "file_name": "string",
            "location": "string",
            "object": "string"
          },
          "language": "string"
        }
      ],
      "subtitle_type": 0
    },
    "thumbnail": {
      "out": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "params": {
        "amount": 0,
        "aspect_ratio": 0,
        "dots": [
          {}
        ],
        "dots_ms": [
          {}
        ],
        "duration": 0,
        "format": 0,
        "frame_type": "INTRA",
        "height": 0,
        "max_length": 0,
        "output_filename": "string",
        "start_time": 0,
        "threshold": 0,
        "time": 0,
        "type": "TIME",
        "width": 0
      },
      "tar": 0
    },
    "trans_template_id": [
      {}
    ],
    "transcodingId": "string",
    "watermarks": [
      {
        "image_watermark": {
          "base": "input",
          "dx": "string",
          "dy": "string",
          "height": "string",
          "image_process": "string",
          "random_time_max": "string",
          "random_time_min": "string",
          "referpos": "string",
          "timeline_duration": "string",
          "timeline_start": "string",
          "width": "string"
        },
        "input": {
          "bucket": "string",
          "file_name": "string",
          "location": "string",
          "object": "string"
        },
        "template_id": "string",
        "text_context": "string",
        "text_watermark": {
          "base": "input",
          "dx": "string",
          "dy": "string",
          "font_color": "string",
          "font_name": "string",
          "font_size": 0,
          "random_time_max": "string",
          "random_time_min": "string",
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
hcloud MPC CreateVodTranscodingTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  task_id
    integer    任务ID。
    如果返回值为200 OK，为接受任务后产生的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "task_id": 0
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
