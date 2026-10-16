# CreateAuthRandom

根据会议ID + 密码鉴权返回鉴权随机数，如果是小程序调用时，需要企业支持小程序功能

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v2/mms/ncms/conferences/auth/random`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Meeting CreateAuthRandom --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting CreateAuthRandom --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "conf_id": "value",
    "guest_waiting": 1
  }
}
```

```bash
hcloud Meeting CreateAuthRandom --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
