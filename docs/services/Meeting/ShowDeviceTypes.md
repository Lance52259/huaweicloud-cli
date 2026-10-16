# ShowDeviceTypes

企业管理员通过该接口获取所有的专业会议终端类型。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/termdevtype`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
```

## 请求示例

```bash
hcloud Meeting ShowDeviceTypes --cli-profile=profileName --X-Access-Token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].type
    string    终端类型，区分自研和第三方终端。
    * TE：华为自研硬终端
    * 3rd：第三方硬终端
  [N].model
    string    终端型号，枚举类型。
    * TE10
    * TE20
    * TE30
    * TE40
    * TE50
    * TE60
    * HUAWEI Box 300
    * HUAWEI Box 500
    * HUAWEI Box 600
    * HUAWEI Box 700
    * HUAWEI Box 900
    * DP300
    * HUAWEI Box 200
    * HUAWEI Box 300
    * HUAWEI Box 500
    * HUAWEI Board
    * polycomcisco
  [N].enableActiveCode
    boolean    是否支持激活码。
  [N].resolution
    string    屏幕分辨率。1080P、720P等。
  [N].supportProjectionCode
    boolean    是否支持投影码。
  [N].supportSVC
    boolean    是否支持SVC。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "enableActiveCode": true,
    "model": "TE10",
    "resolution": "720P",
    "supportProjectionCode": false,
    "supportSVC": true,
    "type": "TE"
  },
  {
    "enableActiveCode": true,
    "model": "kEJjXW0yx59jNZzz0iodb9OcL1mgrvU0",
    "resolution": "1080P",
    "supportProjectionCode": false,
    "supportSVC": true,
    "type": "3rd"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "USG.000000003",
  "error_msg": "请检查参数是否合法 ",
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
