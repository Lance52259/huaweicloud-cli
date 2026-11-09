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

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud MPC CreateMpeCallBack --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateMpeCallBack --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "complete_ratio": 0,
    "description": "string",
    "meta_data": {
      "audio_bit_rate": 0,
      "audio_codec_name": "string",
      "bit_rate": 0,
      "channels": 0,
      "codec_name": "string",
      "duration": 0,
      "frame_rate": 0,
      "height": 0,
      "is_audio": true,
      "pack_type": "string",
      "sample": 0,
      "video_size": 0,
      "width": 0
    },
    "status": "string",
    "task_id": "string",
    "task_type": "CONCAT"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MPC CreateMpeCallBack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
