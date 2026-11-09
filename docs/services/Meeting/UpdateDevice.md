# UpdateDevice

企业管理员通过该接口修改专业会议终端。
> 如果需要修改Ideahub、SmartRooms、智慧屏TV请使用[[修改用户](https://support.huaweicloud.com/api-meeting/meeting_21_0068.html)](tag:hws)[[修改用户](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0068.html)](tag:hk)接口。


- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/dcs/corp/device/{{sn}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --sn
    required    string    path    终端SN号，仅可包含数字、字母和下划线。
  --country
    optional    string    body    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  --deptCode
    optional    string    body    部门编码，默认为根部门。
    默认值：1。
  --description
    optional    string    body    终端描述。
  --email
    optional    string    body    邮箱地址。
  --name
    optional    string    body    终端名称，建议为具体位置。
  --phone
    optional    string    body    手机号，必须加上国家码。
    例如中国大陆手机为“+86xxxxxxxxxxx”，当填写手机号时 “country”参数必填。
    手机号只允许输入纯数字。
    > 手机号或者邮箱至少填写一个。
  --prjCodeMode
    optional    integer    body    投影码生成模式，默认为自动。
    * 0：自动(该模式下根据消息上报的IP地址内部控制复杂度。
      私网地址配置成简单模式，公网地址配置成复杂模式)
    * 1：简单
    * 2：复杂
  --status
    optional    integer    body    终端状态。
    * 0：正常
    * 1：冻结
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting UpdateDevice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdateDevice --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "country": "chinaPR",
    "deptCode": "1",
    "description": "description",
    "email": "email@huawei.com",
    "name": "杭州XX大楼XXX会议室",
    "phone": "+86123456789",
    "prjCodeMode": 0,
    "status": 0
  },
  "path": {
    "sn": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting UpdateDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "USG.201050002",
  "error_msg": "设备名称已存在",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "USG.000000004",
  "error_msg": "Illegal request",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
