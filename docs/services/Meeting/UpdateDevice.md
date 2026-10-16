# UpdateDevice

企业管理员通过该接口修改专业会议终端。
> 如果需要修改Ideahub、SmartRooms、智慧屏TV请使用[[修改用户](https://support.huaweicloud.com/api-meeting/meeting_21_0068.html)](tag:hws)[[修改用户](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0068.html)](tag:hk)接口。


- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/dcs/corp/device/{{sn}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Meeting UpdateDevice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdateDevice --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "country": "value",
    "deptCode": "value",
    "description": "value",
    "email": "value",
    "name": "value",
    "phone": "value",
    "prjCodeMode": 1,
    "status": 1
  },
  "path": {
    "sn": "value"
  }
}
```

```bash
hcloud Meeting UpdateDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
