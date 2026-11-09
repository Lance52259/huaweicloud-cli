# CreateVisionActiveCode

企业管理员生成智慧屏、电子白板（SmartRooms）、Ideahub的激活码。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/dcs/corp/vision/activecode`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting CreateVisionActiveCode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting CreateVisionActiveCode --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "country": "string",
    "deptCode": "string",
    "description": "string",
    "devName": "string",
    "devType": "string",
    "emailAddr": "string",
    "smsNumber": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting CreateVisionActiveCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
