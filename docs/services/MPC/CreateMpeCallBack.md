# CreateMpeCallBack

## 典型场景 ##
  mpe通知mpc。
## 接口功能 ##
  mpe调用此接口通知mpc转封装等结果。
## 接口约束 ##
  无。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/mpe/notification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --complete_ratio
    optional    integer    body    任务完成进度百分比值。
  --description
    optional    string    body    任务执行描述。
  --meta_data.audio_bit_rate
    optional    integer    body    音频码率。
  --meta_data.audio_codec_name
    optional    string    body    音频编码类型。
  --meta_data.bit_rate
    optional    integer    body    码率。
  --meta_data.channels
    optional    integer    body    声道数。
  --meta_data.codec_name
    optional    string    body    编码类型名称。
  --meta_data.duration
    optional    number    body    视频时长。
  --meta_data.frame_rate
    optional    integer    body    帧率。
    
    取值范围：0或[5,60]，0表示自适应。
    
    单位：帧每秒。
    
    > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  --meta_data.height
    optional    integer    body    视频高度。
  --meta_data.is_audio
    optional    boolean    body    是否音频。
  --meta_data.pack_type
    optional    string    body    封装类型。
  --meta_data.sample
    optional    integer    body    采样率。
  --meta_data.video_size
    optional    integer    body    视频大小。
  --meta_data.width
    optional    integer    body    视频宽度。
  --status
    optional    string    body    任务状态。
  --task_id
    optional    string    body    任务ID。
  --task_type
    optional    string    body    任务类型
```

## 请求示例

1. 执行 `hcloud MPC CreateMpeCallBack --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateMpeCallBack --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "complete_ratio": 1,
    "description": "value",
    "meta_data": {
      "audio_bit_rate": 1,
      "audio_codec_name": "value",
      "bit_rate": 1,
      "channels": 1,
      "codec_name": "value",
      "duration": 1,
      "frame_rate": 1,
      "height": 1,
      "is_audio": true,
      "pack_type": "value",
      "sample": 1,
      "video_size": 1,
      "width": 1
    },
    "status": "value",
    "task_id": "value",
    "task_type": "value"
  }
}
```

```bash
hcloud MPC CreateMpeCallBack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
