# DetectLiveByUrlIntl

动作活体检测是通过判断视频中的人物动作与传入动作列表是否一致来识别视频中人物是否为活体。如果有多张人脸出现，则选取最大的人脸进行判定。

- 云服务：FRS（FRS）
- 接口版本：v2
- 请求方式：`POST 02 /v2/{{project_id}}/live-detect`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。FRS支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。当前仅支持按需计费模式。
    
    获取方法：进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用FRS服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用FRS服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用FRS服务，账单的企业项目会被分类到"default"中。
  --actions
    required    string    body    动作代码顺序列表，英文逗号（,）分隔。建议单动作，目前支持的动作有：
    • 1：左摇头
    • 2：右摇头
    • 3：点头
    • 4：嘴部动作
    • 5：眨眼
  --video_url
    required    string    body    [视频的URL路径，目前仅支持华为云上OBS的URL，且人脸识别服务有权限读取该OBS桶的数据。
    开通读取权限的操作请参见[服务授权](https://support.huaweicloud.com/api-face/face_02_0006.html)。视频要求：
    • 视频Base64编码后大小不超过8MB。
    • 限制视频时长1～15秒。
    • 建议帧率10fps～30fps。
    • 封装格式：mp4、avi、flv、webm、asf、mov。
    • 视频编码格式： h261、h263、h264、hevc、vc1、vp8、vp9、wmv3。](tag:hc)
    [视频的URL路径，目前仅支持华为云上OBS的URL，且人脸识别服务有权限读取该OBS桶的数据。
              开通读取权限的操作请参见[服务授权](https://support.huaweicloud.com/intl/zh-cn/api-face/face_02_0006.html)。视频要求：
              • 视频Base64编码后大小不超过8MB。
              • 限制视频时长1～15秒。
              • 建议帧率10fps～30fps。
              • 封装格式：mp4、avi、flv、webm、asf、mov。
              • 视频编码格式： h261、h263、h264、hevc、vc1、vp8、vp9、wmv3。](tag:hk)
  --action_time
    optional    string    body    该参数为动作时间数组拼接的字符串，数组的长度和actions的数量一致，每一项代表了对应次序动作的起始时间和结束时间，单位为距视频开始的毫秒数。
  --nod_threshold
    optional    number    body    该参数为点头动作幅度的判断门限，取值范围：[1,90]，默认为10，单位为度。该值设置越大，则越难判断为点头。
```

## 请求示例

1. 执行 `hcloud FRS DetectLiveByUrlIntl --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FRS DetectLiveByUrlIntl --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action_time": "value",
    "actions": "value",
    "nod_threshold": 1,
    "video_url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud FRS DetectLiveByUrlIntl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  video-result.alive
    boolean    是否是活体。
  video-result.actions.[N].confidence
    number    置信度，取值范围0～1。
  video-result.actions.[N].action
    integer    动作编号，取值范围：[1,2,3,4,5]，其中：
    • 1：左摇头
    • 2：右摇头
    • 3：点头
    • 4：嘴部动作
    • 5：眨眼
  video-result.picture
    string    检测出最大人脸的图片base64。
  warning-list.[N].warningCode
    integer    警告ID。
  warning-list.[N].warningMsg
    string    告警消息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "video-result": {
    "actions": [
      {
        "action": 1,
        "confidence": 0.823
      },
      {
        "action": 3,
        "confidence": 0.823
      },
      {
        "action": 2,
        "confidence": 0.823
      }
    ],
    "alive": true,
    "picture": "/9j/4AAQSkZJRgABAQEAYABgAAD/2w..."
  },
  "warning-list": []
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FRS.0701",
  "error_msg": "Parse video data failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
