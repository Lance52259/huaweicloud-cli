# CreateVisionActiveCode

企业管理员生成智慧屏、电子白板（SmartRooms）、Ideahub的激活码。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/dcs/corp/vision/activecode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --devName
    required    string    body    终端的名称。
  --devType
    required    string    body    终端类型。
    - idea-hub：智能协作大屏
    - huawei-vision：智慧屏TV
    - welink-desktop(iwb)：SmartRooms会议版
    - smart-rooms：SmartRooms完整版
  --country
    optional    string    body    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  --deptCode
    optional    string    body    部门编码，若不携带则默认根部门。
  --description
    optional    string    body    描述信息。
  --emailAddr
    optional    string    body    邮箱地址。
    > 如无中国大陆手机号，则邮箱必填。
  --smsNumber
    optional    string    body    号码信息，如果为手机号，必须加上国家码。
    例如中国大陆手机+86xxxxxxx，当填写手机号时 “country”参数必填,手机格式必须满足(^$|^[+]?[0-9]+$)
```

## 请求示例

1. 执行 `hcloud Meeting CreateVisionActiveCode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting CreateVisionActiveCode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "country": "value",
    "deptCode": "value",
    "description": "value",
    "devName": "value",
    "devType": "value",
    "emailAddr": "value",
    "smsNumber": "value"
  }
}
```

```bash
hcloud Meeting CreateVisionActiveCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  activeCode
    string    激活码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
