# BatchUpdateUserStatus

企业管理员通过该接口批量修改用户状态，当用户帐号数资源或者电子白板（SmartRooms）资源到期后，若企业内对应资源的用户帐号超过数量后会被系统随机自动停用，此时可通过该接口修改用户的状态。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/dcs/corp/member/status/{{value}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --value
    required    integer    path    用户的新状态。
    - 0，启用
    - 1，停用
  --accountType
    optional    integer    query    帐号类型。默认0。
    * 0：华为云会议帐号。用于帐号/密码鉴权方式
    * 1：第三方User ID，用于App ID鉴权方式
  --[N]
    optional    array<string>    body    -
```

## 请求示例

1. 执行 `hcloud Meeting BatchUpdateUserStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting BatchUpdateUserStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "value": 1
  },
  "query": {
    "accountType": 1
  }
}
```

```bash
hcloud Meeting BatchUpdateUserStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "USG.201040000",
  "error_msg": "用户帐号不存在",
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
