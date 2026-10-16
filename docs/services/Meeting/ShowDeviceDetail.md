# ShowDeviceDetail

企业管理员通过该接口查询专业会议终端详情。
> 如果需要查询Ideahub、SmartRooms、智慧屏TV详情请使用[[查询用户详情](https://support.huaweicloud.com/api-meeting/meeting_21_0069.html)](tag:hws)[[查询用户详情](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0069.html)](tag:hk)接口。


- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/corp/device/{{sn}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --sn
    required    string    path    终端SN号，仅可包含数字、字母和下划线。
```

## 请求示例

```bash
hcloud Meeting ShowDeviceDetail --cli-profile=profileName --X-Access-Token=value --sn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    终端名称。
  type
    string    终端类型，区分自研和第三方终端。
  model
    string    终端型号，枚举类型。当前支持TE系列和部分第三方硬件终端，具体的终端类型可以通过[[获取所有终端类型](https://support.huaweicloud.com/api-meeting/meeting_21_0092.html)](tag:hws)[[获取所有终端类型](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0092.html)](tag:hk)接口查询。
  sn
    string    终端SN号，仅可包含数字、字母和下划线。
  account
    string    硬终端对应的内置帐号。
  number
    string    终端绑定的号码。
  prjCodeMode
    integer    投影码生成模式。
    * 0：自动(该模式下根据消息上报的IP地址内部控制复杂度：私网地址配置成简单模式；公网地址配置成复杂模式)
    * 1：简单
    * 2：复杂
  deptCode
    string    部门编码。
  deptName
    string    部门名称。
  deptNamePath
    string    部门名称路径。
  phone
    string    手机号。
  country
    string    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  email
    string    邮箱地址。
  description
    string    终端描述。
  status
    integer    终端状态。
    * 0、正常
    * 1、停用"
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account": "5c10fb8f62874c00bcfea9a96a6f9f9a",
  "country": "chinaPR",
  "deptCode": "1",
  "deptName": "根部门",
  "deptNamePath": "根部门",
  "description": "description",
  "email": "email@huawei.com",
  "model": "TE10",
  "name": "Hangzhou Z5-3-A29",
  "number": "+8657106885",
  "phone": "+86123456789",
  "prjCodeMode": 0,
  "sn": "eT6KJz2B80iBkSeAbSQLUxltHNF6e7",
  "status": 0,
  "type": "TE"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "USG.201050000",
  "error_msg": "设备不存在",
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
