# CreateMixJob

调用此接口创建合流转码任务。

支持纯音频录制和音视频录制：

- 纯音频录制

  encode_template填audio_only，音频合流会动态选择最大三方的声音。

  layout_template、layout_panes以及其他视频相关参数都不填，填就忽略。

- 音视频录制（包括共享桌面）

  encode_template非audio_only，layout_template、layout_panes必须非空。

  音频合流会动态选择最大三方的声音。

  API触发合流录制流名规则：{jobtype}\_{jobid}\_{roomid}，其中jobtype取值为'm'代表合流录制。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v2
- 请求方式：`POST /v2/apps/{{app_id}}/mix-stream-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --app_id
    required    string    path    应用id
  --mix_param.encode_template
    required    string    body    输出编码模板名称
    - 1920*1080_30_4620：输出流是1080p，帧率30，码率4.62Mbps
    - 1920*1080_30_3150：输出流是1080p，帧率30，码率3.15Mbps
    - 1920*1080_15_3460：输出流是1080p，帧率15，码率3.46Mbps
    - 1920*1080_15_2080：输出流是1080p，帧率15，码率2.08Mbps
    - 1280*720_30_3420：输出流是720p，帧率30，码率3.42Mbps
    - 1280*720_30_1710：输出流是720p，帧率30，码率1.71Mbps
    - 1280*720_15_2260：输出流是720p，帧率15，码率2.26Mbps
    - 1280*720_15_1130：输出流是720p，帧率15，码率1.13Mbps
    - 640*480_30_1500：输出流是480p，帧率30，码率1.50Mbps
    - 640*480_15_500：输出流是480p，帧率15，码率500Kbps
    - 640*480_30_1000 输出流是480p，帧率30，码率1000Kbps
    - 480*360_30_490：输出流是360p，帧率30，码率490Kbps
    - 480*360_15_320：输出流是360p，帧率15，码率320Kbps
  --mix_param.room_id
    required    string    body    房间id
  --mix_param.background_image
    optional    string    body    画布背景图地址，图片先上传obs，格式s3://bucket/object。默认使用等比缩放裁剪，保证铺满。
  --mix_param.default_user_background_image
    optional    string    body    默认用户背景图地址，图片先上传obs，格式s3://bucket/object。默认使用等比缩放裁剪，保证铺满。
  --mix_param.layout_panes.[N].crop_mode
    optional    string    body    裁剪模式，自定义布局场景下填写本字段，支持两种模式：
      - KEEP_RATIO_PADDING ：保持比例留边。
      - KEEP_RATIO_CROP ：保持比例裁剪。
  --mix_param.layout_panes.[N].filling_policy
    optional    string    body    填充策略，仅限屏幕共享模板(包括screen_share_right、screen_share_left)场景下填写本字段，支持两种模式：
      - FIXED_USER ：固定用户填充。
      - SHARED_SCREEN ：共享屏幕填充。
  --mix_param.layout_panes.[N].height
    optional    number    body    窗格高，归一化百分比，小数取值范围在float内，自定义布局场景下填写本字段。
  --mix_param.layout_panes.[N].id
    optional    integer    body    窗口id，从1开始编号
  --mix_param.layout_panes.[N].user_id
    optional    string    body    加入房间的用户id
  --mix_param.layout_panes.[N].video_type
    optional    string    body    标识视频流的类型，可选摄像头流或者屏幕分享流。
    
    - CAMERASTREAM：摄像头视频流
    - SCREENSTREAM：屏幕分享视频流
    
    默认为CAMERASTREAM。
  --mix_param.layout_panes.[N].width
    optional    number    body    窗格宽，归一化百分比，小数取值范围在float内，自定义布局场景下填写本字段。
  --mix_param.layout_panes.[N].x
    optional    number    body    坐标x，归一化百分比，画布上该画面左上角的横坐标的相对值，范围是 [0.0,1.0]。从左到右布局，0.0在最左端，1.0在最右端，小数取值范围在float内，自定义布局场景下填写本字段。
  --mix_param.layout_panes.[N].y
    optional    number    body    坐标y，归一化百分比，画布上该画面左上角的纵坐标的相对值，范围是 [0.0,1.0]。从上到下布局，0.0在最上端，1.0在最下端，小数取值范围在float内，自定义布局场景下填写本字段。
  --mix_param.layout_panes.[N].zorder
    optional    integer    body    叠放顺序，0为最底层，1层在0层之上，以此类推，最大支持25层，自定义布局场景下填写本字段。
  --mix_param.layout_template
    optional    string    body    视频布局模板编号，不混视频的时候，不需要带。
    - nine_grids_view：九宫格模板（自适应模板）
    - screen_share_left：主视图在左边的屏幕共享模板（自适应模板）
    - screen_share_right：主视图在右边的屏幕共享模板（自适应模板）
    - custom：自定义布局
  --mix_param.max_idle_time
    optional    integer    body    最长空闲频道时间。
    
    取值范围：[5，43200]，默认值为30。
    
    单位：秒。
    
    如果频道内无连麦方的状态持续超过该时间，录制程序会自动退出。退出后，再次调用start请求，会产生新的录制任务。
    
    连麦方指：joiner或者publisher的用户。
  --mix_param.screen_background_image
    optional    string    body    共享屏幕的背景图地址，图片先上传obs，格式s3://bucket/object。
    
    在一大多小的布局场景下，无论大窗是显示非指定用户（屏幕共享人的桌面）还是指定用户的共享桌面，都通过该字段指定背景图。
  --mix_param.user_background_images.[N].image_uri
    optional    string    body    需要设置背景图的地址，图片先上传obs，格式s3://bucket/object
  --mix_param.user_background_images.[N].user_id
    optional    string    body    需要设置背景图的用户ID
  --record_param.record_rule_id
    optional    string    body    录制规则id。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudRTC CreateMixJob/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC CreateMixJob/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "mix_param": {
      "background_image": "string",
      "default_user_background_image": "string",
      "encode_template": "1920*1080_30_4620",
      "layout_panes": [
        {
          "crop_mode": "KEEP_RATIO_PADDING",
          "filling_policy": "FIXED_USER",
          "height": 0,
          "id": 0,
          "user_id": "string",
          "video_type": "CAMERASTREAM",
          "width": 0,
          "x": 0,
          "y": 0,
          "zorder": 0
        }
      ],
      "layout_template": "string",
      "max_idle_time": 0,
      "room_id": "string",
      "screen_background_image": "string",
      "user_background_images": [
        {
          "image_uri": "string",
          "user_id": "string"
        }
      ]
    },
    "record_param": {
      "record_rule_id": "string"
    }
  },
  "path": {
    "app_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudRTC CreateMixJob/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  job_id
    string    任务编号，可以用于修改、查看和停止合流任务
  stream_name
    string    流名
  app_id
    string    应用id
  room_id
    string    房间id
  mix_param.room_id
    string    房间id
  mix_param.encode_template
    string    输出编码模板名称
    - 1920*1080_30_4620：输出流是1080p，帧率30，码率4.62Mbps
    - 1920*1080_30_3150：输出流是1080p，帧率30，码率3.15Mbps
    - 1920*1080_15_3460：输出流是1080p，帧率15，码率3.46Mbps
    - 1920*1080_15_2080：输出流是1080p，帧率15，码率2.08Mbps
    - 1280*720_30_3420：输出流是720p，帧率30，码率3.42Mbps
    - 1280*720_30_1710：输出流是720p，帧率30，码率1.71Mbps
    - 1280*720_15_2260：输出流是720p，帧率15，码率2.26Mbps
    - 1280*720_15_1130：输出流是720p，帧率15，码率1.13Mbps
    - 640*480_30_1500：输出流是480p，帧率30，码率1.50Mbps
    - 640*480_15_500：输出流是480p，帧率15，码率500Kbps
    - 640*480_30_1000 输出流是480p，帧率30，码率1000Kbps
    - 480*360_30_490：输出流是360p，帧率30，码率490Kbps
    - 480*360_15_320：输出流是360p，帧率15，码率320Kbps
  mix_param.max_idle_time
    integer    最长空闲频道时间。
    
    取值范围：[5，43200]，默认值为30。
    
    单位：秒。
    
    如果频道内无连麦方的状态持续超过该时间，录制程序会自动退出。退出后，再次调用start请求，会产生新的录制任务。
    
    连麦方指：joiner或者publisher的用户。
  mix_param.layout_template
    string    视频布局模板编号，不混视频的时候，不需要带。
    - nine_grids_view：九宫格模板（自适应模板）
    - screen_share_left：主视图在左边的屏幕共享模板（自适应模板）
    - screen_share_right：主视图在右边的屏幕共享模板（自适应模板）
    - custom：自定义布局
  mix_param.default_user_background_image
    string    默认用户背景图地址，图片先上传obs，格式s3://bucket/object。默认使用等比缩放裁剪，保证铺满。
  mix_param.screen_background_image
    string    共享屏幕的背景图地址，图片先上传obs，格式s3://bucket/object。
    
    在一大多小的布局场景下，无论大窗是显示非指定用户（屏幕共享人的桌面）还是指定用户的共享桌面，都通过该字段指定背景图。
  mix_param.background_image
    string    画布背景图地址，图片先上传obs，格式s3://bucket/object。默认使用等比缩放裁剪，保证铺满。
  mix_param.layout_panes.[N].id
    integer    窗口id，从1开始编号
  mix_param.layout_panes.[N].user_id
    string    加入房间的用户id
  mix_param.layout_panes.[N].video_type
    string    标识视频流的类型，可选摄像头流或者屏幕分享流。
    
    - CAMERASTREAM：摄像头视频流
    - SCREENSTREAM：屏幕分享视频流
    
    默认为CAMERASTREAM。
  mix_param.layout_panes.[N].x
    number    坐标x，归一化百分比，画布上该画面左上角的横坐标的相对值，范围是 [0.0,1.0]。从左到右布局，0.0在最左端，1.0在最右端，小数取值范围在float内，自定义布局场景下填写本字段。
  mix_param.layout_panes.[N].y
    number    坐标y，归一化百分比，画布上该画面左上角的纵坐标的相对值，范围是 [0.0,1.0]。从上到下布局，0.0在最上端，1.0在最下端，小数取值范围在float内，自定义布局场景下填写本字段。
  mix_param.layout_panes.[N].width
    number    窗格宽，归一化百分比，小数取值范围在float内，自定义布局场景下填写本字段。
  mix_param.layout_panes.[N].height
    number    窗格高，归一化百分比，小数取值范围在float内，自定义布局场景下填写本字段。
  mix_param.layout_panes.[N].zorder
    integer    叠放顺序，0为最底层，1层在0层之上，以此类推，最大支持25层，自定义布局场景下填写本字段。
  mix_param.layout_panes.[N].crop_mode
    string    裁剪模式，自定义布局场景下填写本字段，支持两种模式：
      - KEEP_RATIO_PADDING ：保持比例留边。
      - KEEP_RATIO_CROP ：保持比例裁剪。
  mix_param.layout_panes.[N].filling_policy
    string    填充策略，仅限屏幕共享模板(包括screen_share_right、screen_share_left)场景下填写本字段，支持两种模式：
      - FIXED_USER ：固定用户填充。
      - SHARED_SCREEN ：共享屏幕填充。
  mix_param.user_background_images.[N].user_id
    string    需要设置背景图的用户ID
  mix_param.user_background_images.[N].image_uri
    string    需要设置背景图的地址，图片先上传obs，格式s3://bucket/object
  record_param.record_rule_id
    string    录制规则id。
  create_time
    string    任务创建的时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC
  update_time
    string    任务中的布局更新的时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC
  state
    string    任务状态。
    
    - INIT：任务正在初始化
    - RUNNING：任务正在运行
    - STOPPED：任务已停止
  stop_reason
    string    任务结束原因
    - TENANT_STOP
    - EXCEED_MAX_IDLE_TIME
    - INTERNAL_ERROR
  description
    string    状态描述，对state字段的一些补充说明，可用于人工查阅。
  start_time
    string    任务开始时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC
  stop_time
    string    任务结束时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_id": "123456789abcdefghijklmno",
  "create_time": "2021-04-16T16:22:44Z",
  "job_id": "607824b4fa163e19fe301cc817dda855",
  "mix_param": {
    "encode_template": "1920x1080_30_4620",
    "layout_template": "nine_grids_view",
    "max_idle_time": 0,
    "room_id": "gigu"
  },
  "record_param": {
    "record_rule_id": "5f5e172b9016ed5b0961a43"
  },
  "room_id": "gigu",
  "start_time": "2021-04-16T16:22:44Z",
  "state": "INIT",
  "stop_time": "0001-01-01T00:00:00Z",
  "stream_name": "m_607824b4fa163e19fe301cc817dda855_gigu",
  "update_time": "2021-04-16T16:22:44Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "RTC.00002xxx",
  "error_msg": "InternalError"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
