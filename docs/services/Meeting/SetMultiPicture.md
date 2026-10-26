# SetMultiPicture

设置会议多画面。该接口废弃不用，请使用“[[设置自定义多画面](https://support.huaweicloud.com/api-meeting/meeting_21_0418.html)](tag:hws)[[设置自定义多画面](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0418.html)](tag:hk)”接口。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/mmc/control/conferences/display/multiPicture`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Conference-Authorization
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --conferenceID
    required    string    query    会议ID。
  --manualSet
    required    integer    body    是否为手工设置多画面。
    - 0: 系统自动多画面
    - 1: 手工设置多画面
  --imageType
    optional    string    body    多画面数目。手工设置多画面时有效。
    - Single: 单画面
    - Two: 二画面
    - Three: 三画面
    - Four: 四画面
    - Six: 六画面
    - Nine: 九画面
    - Sixteen: 十六画面
  --subscriberInPics.[N].index
    optional    integer    body    多画面中每个画面的编号。编号从1开始。
    默认值为1。
  --subscriberInPics.[N].isAssistStream
    optional    integer    body    是否为辅流。默认值为0。
    - 0: 不是辅流
    - 1: 是辅流
  --subscriberInPics.[N].subscriber.[N]
    optional    array<string>    body    每个画面中与会者标识列表，从[[查询会议实时信息](https://support.huaweicloud.com/api-meeting/meeting_21_0029.html)](tag:hws)[[查询会议实时信息](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0029.html)](tag:hk)接口返回的pid中获取。
  --switchTime
    optional    integer    body    表示轮询间隔。单位：秒。
    当同一个子画面中包含有多个与会者时，此参数有效。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting SetMultiPicture --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SetMultiPicture --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "imageType": "value",
    "manualSet": 1,
    "subscriberInPics": [
      {
        "index": 1,
        "isAssistStream": 1,
        "subscriber": [
          {}
        ]
      }
    ],
    "switchTime": 1
  },
  "query": {
    "conferenceID": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting SetMultiPicture --cli-profile=profileName --cli-jsonInput=request.json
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
