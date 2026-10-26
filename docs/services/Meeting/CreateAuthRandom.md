# CreateAuthRandom

根据会议ID + 密码鉴权返回鉴权随机数，如果是小程序调用时，需要企业支持小程序功能

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v2/mms/ncms/conferences/auth/random`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --X-Password
    optional    string    header    会议密码
  --conf_id
    required    string    query    会议ID
  --guest_waiting
    optional    integer    query    0-不支持来宾会前等待页能力（默认）、1-支持来宾会前等待页能力
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting CreateAuthRandom --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting CreateAuthRandom --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "conf_id": "value",
    "guest_waiting": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting CreateAuthRandom --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  random
    string    鉴权随机数
  subject
    string    会议主题
  conf_mode
    string    会议类型模型。
    * COMMON：MCU会议
    * RTC：MMR会议
  webinar
    boolean    是否为网络研讨会
  need_password
    boolean    是否需要密码
  support_applets
    boolean    是否支持小程序
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
