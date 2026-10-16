# ResetActivecode

当硬终端激活码失效时，企业管理员可以通过该接口重置激活码，使用重新获取的激活码激活终端，每24小时可重新激活5次。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/dcs/corp/device/{{sn}}/activecode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --sn
    required    string    path    终端序列号，仅可包含数字、字母和下划线。
  --country
    optional    string    body    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  --emailAddr
    optional    string    body    邮件地址。
    > 号码和邮箱必须填一个，若企业未开启短信功能，则邮箱必填。
  --smsNumber
    optional    string    body    手机号。
    例如中国大陆手机+86xxxxxxxxxxx。当填写手机号时 “country”参数必填。
    > 号码和邮箱必须填一个，若企业未开启短信功能，则邮箱必填。
```

## 请求示例

1. 执行 `hcloud Meeting ResetActivecode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting ResetActivecode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "country": "value",
    "emailAddr": "value",
    "smsNumber": "value"
  },
  "path": {
    "sn": "value"
  }
}
```

```bash
hcloud Meeting ResetActivecode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "USG.201050010",
  "error_msg": "一天内重置设备激活码次数已达到最大值（5次）",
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
