# InviteOperateVideo

该接口用于邀请指定与会者开启、关闭摄像头。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/mmc/control/conferences/participants/video`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Conference-Authorization
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --conferenceID
    required    string    query    会议ID。
  --participantID
    required    string    query    被邀请的与会者标识。
  --status
    required    integer    body    主持人邀请与会者开启/关闭摄像头请求。
    * 1：关闭视频
    * 0：开启视频
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting InviteOperateVideo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting InviteOperateVideo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "status": 0
  },
  "query": {
    "conferenceID": "value",
    "participantID": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting InviteOperateVideo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MMC.111072117",
  "error_msg": "CONF_NOT_SUPPORT_INVITE_OPEN_VIDEO"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
