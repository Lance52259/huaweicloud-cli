# AssociateVmr

企业管理员通过该接口将云会议室分配给用户、专业会议终端（TE10、TE20、HUAWEI Board、HUAWEI Bar 500及HUAWEI Box系列）、智慧屏TV、电子白板（SmartRooms）、IdeaHub。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/dcs/corp/vmr/assign-to-member/{{account}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --account
    required    string    path    帐号。
    * 如果是帐号/密码鉴权方式，是指华为云会议帐号
    * 如果是App ID鉴权方式，是指第三方User ID
    > 一个帐号能分配32个云会议室。
  --accountType
    optional    integer    query    帐号类型。默认0。
    * 0：华为云会议帐号。用于帐号/密码鉴权方式
    * 1：第三方User ID，用于App ID鉴权方式
  --[N]
    optional    array<string>    body    -
```

## 请求示例

1. 执行 `hcloud Meeting AssociateVmr --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting AssociateVmr --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "account": "value"
  },
  "query": {
    "accountType": 1
  }
}
```

```bash
hcloud Meeting AssociateVmr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
