# CreateThumbnailsTask

新建截图任务，视频截图将从首帧开始，按设置的时间间隔截图，最后截取末帧。
待截图的视频文件需要存储在与媒体处理服务同区域的OBS桶中，且该OBS桶已授权。

约束：
  暂只支持生成JPG格式的图片文件。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/thumbnails`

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
  --input.bucket
    required    string    body    OBS的bucket名称。
  --input.location
    required    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --input.object
    required    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --output.bucket
    required    string    body    OBS的bucket名称。
  --output.location
    required    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --output.object
    required    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --canonical_grant_id
    optional    string    body    用户domainId
  --domain_name
    optional    string    body    domain名称
  --input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --original_dir
    optional    integer    body    是否使用原始输出目录。
    
    取值如下：
    - 0：不使用原始输出目录，下发的输出目录后面追加随机目录，防止截图文件outputUri相同被覆盖。
    - 1：使用原始输出目录。
    默认值：0
  --output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --project_id
    optional    string    body    租户Id
  --sync
    optional    integer    body    是否同步处理，同步处理是指不下载全部文件，快速定位到截图位置进行截图。
    
    取值如下：
    - 0：排队处理。
    - 1：同步处理，暂只支持按时间点截单张图。
    默认值：0
  --tar
    optional    integer    body    是否压缩抽帧图片生成tar包。
    
    取值如下：
    - 0：压缩。
    - 1：不压缩
    默认值：1
  --tenant_project_id
    optional    string    body    vod租户Id
  --thumbnail_para.amount
    optional    integer    body    黑点比例大于等于此值认为是黑帧。
  --thumbnail_para.aspect_ratio
    optional    integer    body    纵横比。
  --thumbnail_para.dots.[N]
    optional    array<integer>    body    指定时间截图时的时间点数组，最多支持10个。
  --thumbnail_para.dots_ms.[N]
    optional    array<integer>    body    同步截图下，指定时间截图的时间点数组，单位毫秒
    
    例如输入[1000]，截取视频第1000毫秒位置的图像帧，仅支持一个时间点
  --thumbnail_para.duration
    optional    integer    body    采样类型为“TIME”模式的持续时间，和“time”、“start_time”配合使用，表示从视频文件的第“start_time”开始，持续时间为“duration”，每间隔“time”生成一张截图。
    取值范围：[数字，ToEND]。“ToEND”表示持续到视频结束。
    
    默认值： ToEND。
    
    单位：秒。
    > “duration”必须大于等0，若设置为0，则截图持续时间从“start_time”到视频结束。
  --thumbnail_para.format
    optional    integer    body    截图文件格式。
    
    取值如下：
    
    1：表示jpg格式
  --thumbnail_para.frame_type
    optional    string    body    截图的帧类型
  --thumbnail_para.height
    optional    integer    body    图片高度
    
    取值范围：(96,2160]
    
    单位：px
  --thumbnail_para.max_length
    optional    integer    body    截图最长边的尺寸。宽边尺寸按照该尺寸与原始视频像素等比缩放计算。
    
    
    取值范围：[240,3840]
    
    默认值：480
    
    单位：像素
    
    >
    该参数和width/height选择使用，以width/height优先，若width/height都不等于0，则图片尺寸按width/height得出；反之，则图片尺寸按
    max_length 得出。
    
    > 若该参数和width/height都未选择，则按源片源宽高输出截图
  --thumbnail_para.output_filename
    optional    string    body    截图输出文件名。
    
    - 如果只抽一张图（即：按DOTS方式，指定1个时间点）则按该指定文件名输出图片。
    
    - 如果抽多张图（即：按DOTS方式指定多个时间点或按TIME间隔截图）则输出图片名在该指定文件名基础上在增加时间点（示例：output_filename_10.jpg）。
    
    - 如果指定了压缩抽帧图片生成tar包，则tar包按该指定文件名输出。
  --thumbnail_para.start_time
    optional    integer    body    采样类型为“TIME”模式的开始时间，和“time”配合使用。
    
    默认值：0。
    
    单位：秒。
  --thumbnail_para.threshold
    optional    integer    body    像素值小于此值认为是黑点。
  --thumbnail_para.time
    optional    integer    body    采样截图的时间间隔值。
    
    默认值：12。
    
    单位：秒
  --thumbnail_para.type
    optional    string    body    采样类型。
    
    取值如下：
    - "TIME"：根据时间间隔采样截图。
    - "DOTS"：指定时间点截图。选择同步截图时，需指定此类型。
    - "DOTS_MS"：同步截图指定时间点毫秒值。
    
    默认值："TIME"
  --thumbnail_para.width
    optional    integer    body    图片宽度
    
    取值范围：(96,3840]
    
    单位：px
  --user_data
    optional    string    body    用户自定义数据。
```

## 请求示例

1. 执行 `hcloud MPC CreateThumbnailsTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateThumbnailsTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "canonical_grant_id": "value",
    "domain_name": "value",
    "input": {
      "bucket": "value",
      "file_name": "value",
      "location": "value",
      "object": "value"
    },
    "original_dir": 1,
    "output": {
      "bucket": "value",
      "file_name": "value",
      "location": "value",
      "object": "value"
    },
    "project_id": "value",
    "sync": 1,
    "tar": 1,
    "tenant_project_id": "value",
    "thumbnail_para": {
      "amount": 1,
      "aspect_ratio": 1,
      "dots": [
        {}
      ],
      "dots_ms": [
        {}
      ],
      "duration": 1,
      "format": 1,
      "frame_type": "value",
      "height": 1,
      "max_length": 1,
      "output_filename": "value",
      "start_time": 1,
      "threshold": 1,
      "time": 1,
      "type": "value",
      "width": 1
    },
    "user_data": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC CreateThumbnailsTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  task_id
    string    任务ID。
  status
    string    任务状态
  create_time
    string    任务创建时间
  output.bucket
    string    OBS的bucket名称。
  output.location
    string    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  output.object
    string    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  output.file_name
    string    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  output_file_name
    string    截图文件名称
  thumbnail_time
    string    指定的截图时间点
  description
    string    截图任务描述，当截图出现异常时，此字段为异常的原因
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "task_id": 100211
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
