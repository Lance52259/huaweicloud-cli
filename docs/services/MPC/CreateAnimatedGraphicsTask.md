# CreateAnimatedGraphicsTask

创建动图任务，用于将完整的视频文件或视频文件中的一部分转换为动态图文件，暂只支持输出GIF文件。
待转动图的视频文件需要存储在与媒体处理服务同区域的OBS桶中，且该OBS桶已授权。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/animated-graphics`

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
  --output_param.end
    optional    integer    body    结束时间。
    
    单位：毫秒。
    
    end、start差值最多60秒。
  --output_param.format
    optional    string    body    动图格式，目前仅支持取值 gif
  --output_param.frame_rate
    optional    integer    body    动图帧率。
    
    取值范围：[1,75]
  --output_param.height
    optional    integer    body    输出动图的高。
    
    取值范围：0，-1或[32,2160]之间2的倍数。
    
    >- 若设置为-1， 则高根据宽来自适应，此时“width”不能取-1或0。
    >- 若设置为0，则取原始视频的高，此时“width”只能取0。
  --output_param.start
    optional    integer    body    起始时间，单位：毫秒
  --output_param.width
    optional    integer    body    输出动图的宽。
    
    取值范围：0，-1或[32,3840]之间2的倍数。
    
    >- 若设置为-1， 则宽根据高来自适应，此时“height”不能取-1或0。
    >- 若设置为0，则取原始视频的宽，此时“height”只能取0。
  --user_data
    optional    string    body    用户自定义数据。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MPC CreateAnimatedGraphicsTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateAnimatedGraphicsTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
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
    "output_param": {
      "end": 0,
      "format": "gif",
      "frame_rate": 0,
      "height": 0,
      "start": 0,
      "width": 0
    },
    "user_data": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MPC CreateAnimatedGraphicsTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": 100211
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
