# InviteParticipant

该接口用于邀请与会者加入会议。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/mmc/control/conferences/participants`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Conference-Authorization
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --conferenceID
    required    string    query    会议ID。
  --attendees.[N].name
    required    string    body    与会者名称，长度限制为96个字符。
  --attendees.[N].phone
    required    string    body    号码。支持SIP号码或者手机号码。
    > * 号码可以通过[[查询企业通讯](https://support.huaweicloud.com/api-meeting/meeting_21_0512.html)](tag:hws)[[查询企业通讯](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0512.html)](tag:hk)接口录获取。返回的number是SIP号码，phone是手机号码
    > * 填SIP号码系统会呼叫对应的软终端或者硬终端；填手机号码系统会呼叫手机
    > * 呼叫手机需要开通PSTN权限，否则无法呼叫
  --attendees.[N].type
    required    string    body    终端类型，类型枚举如下：
    * normal：软终端
    * terminal：硬终端
    * outside：外部与会人
    * mobile：用户手机号码
    * ideahub：ideahub
    * board: 电子白板（SmartRooms）。含Maxhub、海信大屏、IdeaHub B2hwvision：华为智慧屏TV
  --attendees.[N].accountId
    optional    string    body    与会者的华为云会议帐号。
  --attendees.[N].deptName
    optional    string    body    部门名称。
  --attendees.[N].deptUUID
    optional    string    body    部门编码。
  --attendees.[N].email
    optional    string    body    邮件地址。
    > 会中邀请不发会议通知，不用填写。
  --attendees.[N].phone2
    optional    string    body    预留字段，取值类型同参数“phone”。
  --attendees.[N].phone3
    optional    string    body    预留字段，取值类型同参数“phone”。
  --attendees.[N].role
    optional    integer    body    会议中的角色。默认为普通与会者。
    - 0: 普通与会者
    - 1: 会议主持人
  --attendees.[N].sms
    optional    string    body    短信通知的手机号码。
    > 会中邀请不发会议通知，不用填写。
  --attendees.[N].userUUID
    optional    string    body    与会者的用户UUID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting InviteParticipant --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting InviteParticipant --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "attendees": [
      {
        "accountId": "nanjinghuiyizhongxin",
        "deptName": "大中华区销售部",
        "deptUUID": "16888",
        "email": "",
        "name": "南京分会场",
        "phone": "+991111234666",
        "phone2": "",
        "phone3": "",
        "role": 0,
        "sms": "",
        "type": "normal",
        "userUUID": "2b8a5f45123d459ebacb8ef8ea32ed66"
      }
    ]
  },
  "query": {
    "conferenceID": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting InviteParticipant --cli-profile=profileName --cli-jsonInput=request.json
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
