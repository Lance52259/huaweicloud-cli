# ShowTaskDetail

## 典型场景 ##
  任务详情查询

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/asset/customization/task/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --task_id
    required    string    query    任务Id
```

## 请求示例

```bash
hcloud VOD ShowTaskDetail --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务Id
  task_type
    string    任务类型
  status
    string    任务状态，包含就绪，处理中，成功，失败，已取消
  error_code
    string    错误码
  error_msg
    string    错误信息
  create_time
    string    任务开始时间
  start_time
    string    任务开始处理时间，多个任务则是第一个任务的开始时间
  end_time
    string    任务处理结束时间，多个任务则是最后一个任务的结束时间
  workflow_task.input.bucket
    string    OBS的bucket名称
  workflow_task.input.object
    string    OBS对象路径
  workflow_task.input.region
    string    桶所在区域
  workflow_task.task_result.[N].task_type
    string    工作流中任务类型
  workflow_task.task_result.[N].transcode_task.template_id
    string    转码模板id
  workflow_task.task_result.[N].transcode_task.status
    string    任务状态，包含成功，失败
  workflow_task.task_result.[N].transcode_task.error_code
    string    错误码
  workflow_task.task_result.[N].transcode_task.error_msg
    string    错误信息
  workflow_task.task_result.[N].transcode_task.output.[N].obs_info.bucket
    string    OBS的bucket名称
  workflow_task.task_result.[N].transcode_task.output.[N].obs_info.object
    string    OBS对象路径
  workflow_task.task_result.[N].transcode_task.output.[N].obs_info.region
    string    桶所在区域
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.bitrate
    integer    总码率，单位：bit/秒
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.container
    string    封装格式
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.duration
    integer    时长，单位：秒
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.video_duration
    number    时长，单位：秒
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.audio_duration
    number    时长，单位：秒
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.float_duration
    number    时长，单位：秒
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.height
    integer    视频高度
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.width
    integer    视频宽度
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.md5
    string    视频md5
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.rotate
    number    视频拍摄角度
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.size
    integer    文件大小，单位：byte
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.video_stream_list.[N].bitrate
    integer    视频码率，单位：bit/s
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.video_stream_list.[N].codec
    string    视频编码格式
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.video_stream_list.[N].fps
    integer    帧率
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.video_stream_list.[N].height
    integer    视频高度
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.video_stream_list.[N].width
    integer    视频宽度
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.audio_stream_list.[N].codec
    string    音频编码格式
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.audio_stream_list.[N].sampling_rate
    integer    音频采样率
  workflow_task.task_result.[N].transcode_task.output.[N].meta_data.audio_stream_list.[N].bitrate
    integer    音频码率，单位：bit/s
  workflow_task.task_result.[N].transcode_task.output.[N].file_url
    string    输出文件播放地址
  workflow_task.task_result.[N].thumbnail_task.status
    string    任务状态，包含成功，失败
  workflow_task.task_result.[N].thumbnail_task.error_code
    string    错误码
  workflow_task.task_result.[N].thumbnail_task.error_msg
    string    错误信息
  workflow_task.task_result.[N].thumbnail_task.output.obs_info.bucket
    string    OBS的bucket名称
  workflow_task.task_result.[N].thumbnail_task.output.obs_info.object
    string    OBS对象路径
  workflow_task.task_result.[N].thumbnail_task.output.obs_info.region
    string    桶所在区域
  workflow_task.task_result.[N].thumbnail_task.output.pic_info_list.[N].object_key
    string    截图在obs桶中路径
  workflow_task.task_result.[N].image_sprite_task.status
    string    任务状态，包含成功，失败
  workflow_task.task_result.[N].image_sprite_task.error_code
    string    错误码
  workflow_task.task_result.[N].image_sprite_task.error_msg
    string    错误信息
  workflow_task.task_result.[N].image_sprite_task.output.obs_info.bucket
    string    OBS的bucket名称
  workflow_task.task_result.[N].image_sprite_task.output.obs_info.object
    string    OBS对象路径
  workflow_task.task_result.[N].image_sprite_task.output.obs_info.region
    string    桶所在区域
  workflow_task.task_result.[N].image_sprite_task.output.height
    integer    雪碧图的高度
  workflow_task.task_result.[N].image_sprite_task.output.width
    integer    雪碧图的宽度
  workflow_task.task_result.[N].image_sprite_task.output.sprite_image_list.[N]
    array<string>    雪碧图对象列表
  edit_media_task.inputs.[N].input.bucket
    string    OBS的bucket名称
  edit_media_task.inputs.[N].input.object
    string    OBS对象路径
  edit_media_task.inputs.[N].input.region
    string    桶所在区域
  edit_media_task.inputs.[N].timeline_start
    string    剪切开始时间
  edit_media_task.inputs.[N].timeline_end
    string    剪切结束时间
  edit_media_task.output.obs_info.bucket
    string    OBS的bucket名称
  edit_media_task.output.obs_info.object
    string    OBS对象路径
  edit_media_task.output.obs_info.region
    string    桶所在区域
  edit_media_task.output.meta_data.bitrate
    integer    总码率，单位：bit/秒
  edit_media_task.output.meta_data.container
    string    封装格式
  edit_media_task.output.meta_data.duration
    integer    时长，单位：秒
  edit_media_task.output.meta_data.video_duration
    number    时长，单位：秒
  edit_media_task.output.meta_data.audio_duration
    number    时长，单位：秒
  edit_media_task.output.meta_data.float_duration
    number    时长，单位：秒
  edit_media_task.output.meta_data.height
    integer    视频高度
  edit_media_task.output.meta_data.width
    integer    视频宽度
  edit_media_task.output.meta_data.md5
    string    视频md5
  edit_media_task.output.meta_data.rotate
    number    视频拍摄角度
  edit_media_task.output.meta_data.size
    integer    文件大小，单位：byte
  edit_media_task.output.meta_data.video_stream_list.[N].bitrate
    integer    视频码率，单位：bit/s
  edit_media_task.output.meta_data.video_stream_list.[N].codec
    string    视频编码格式
  edit_media_task.output.meta_data.video_stream_list.[N].fps
    integer    帧率
  edit_media_task.output.meta_data.video_stream_list.[N].height
    integer    视频高度
  edit_media_task.output.meta_data.video_stream_list.[N].width
    integer    视频宽度
  edit_media_task.output.meta_data.audio_stream_list.[N].codec
    string    音频编码格式
  edit_media_task.output.meta_data.audio_stream_list.[N].sampling_rate
    integer    音频采样率
  edit_media_task.output.meta_data.audio_stream_list.[N].bitrate
    integer    音频码率，单位：bit/s
  edit_media_task.output.file_url
    string    输出文件播放地址
  session_context
    string    用户自定义数据
  callback_url
    string    客户回调地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "callback_url": "string",
  "create_time": "string",
  "edit_media_task": {
    "inputs": [
      {
        "input": {
          "bucket": "string",
          "object": "string",
          "region": "string"
        },
        "timeline_end": "string",
        "timeline_start": "string"
      }
    ],
    "output": {
      "file_url": "string",
      "meta_data": {
        "audio_duration": 0,
        "audio_stream_list": [
          {
            "bitrate": 0,
            "codec": "string",
            "sampling_rate": 0
          }
        ],
        "bitrate": 0,
        "container": "string",
        "duration": 0,
        "float_duration": 0,
        "height": 0,
        "md5": "string",
        "rotate": 0,
        "size": 0,
        "video_duration": 0,
        "video_stream_list": [
          {
            "bitrate": 0,
            "codec": "string",
            "fps": 0,
            "height": 0,
            "width": 0
          }
        ],
        "width": 0
      },
      "obs_info": {
        "bucket": "string",
        "object": "string",
        "region": "string"
      }
    }
  },
  "end_time": "string",
  "error_code": "string",
  "error_msg": "string",
  "session_context": "string",
  "start_time": "string",
  "status": "string",
  "task_id": "string",
  "task_type": "string",
  "workflow_task": {
    "input": {
      "bucket": "string",
      "object": "string",
      "region": "string"
    },
    "task_result": [
      {
        "image_sprite_task": {
          "error_code": "string",
          "error_msg": "string",
          "output": {
            "height": 0,
            "obs_info": {
              "bucket": "string",
              "object": "string",
              "region": "string"
            },
            "sprite_image_list": [
              "string"
            ],
            "width": 0
          },
          "status": "string"
        },
        "task_type": "string",
        "thumbnail_task": {
          "error_code": "string",
          "error_msg": "string",
          "output": {
            "obs_info": {
              "bucket": "string",
              "object": "string",
              "region": "string"
            },
            "pic_info_list": [
              {
                "object_key": "string"
              }
            ]
          },
          "status": "string"
        },
        "transcode_task": {
          "error_code": "string",
          "error_msg": "string",
          "output": [
            {
              "file_url": "string",
              "meta_data": {
                "audio_duration": 0,
                "audio_stream_list": [
                  {
                    "bitrate": 0,
                    "codec": "string",
                    "sampling_rate": 0
                  }
                ],
                "bitrate": 0,
                "container": "string",
                "duration": 0,
                "float_duration": 0,
                "height": 0,
                "md5": "string",
                "rotate": 0,
                "size": 0,
                "video_duration": 0,
                "video_stream_list": [
                  {
                    "bitrate": 0,
                    "codec": "string",
                    "fps": 0,
                    "height": 0,
                    "width": 0
                  }
                ],
                "width": 0
              },
              "obs_info": {
                "bucket": "string",
                "object": "string",
                "region": "string"
              }
            }
          ],
          "status": "string",
          "template_id": "string"
        }
      }
    ]
  }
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
