# UpdateResource

企业修改资源的过期时间、停用状态。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/dcs/sp/corp/{{corp_id}}/resource`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --corp_id
    required    string    path    企业id。
  --[N].expireDate
    optional    integer    body    到期时间。
  --[N].id
    optional    string    body    资源标识。
  --[N].isDisabled
    optional    boolean    body    资源是否被停用。
  --[N].type
    optional    string    body    资源类型，企业内ID和TYPE唯一标识一个资源项，若只传资源ID可能会修改多个资源的信息。
    - VMR        - 云会议室
    - CONF_CALL  - 会议并发数
    - HARD_1080P - 1080P硬终端
    - HARD_720P  - 720P硬终端
    - SOFT       - 软终端用户数
    - ROOM       - 大屏软终端
    - LIVE       - 直播推流
    - RECORD     - 录播空间
    - HARD_THIRD_PARTY - 第三方硬终端帐号
    - HUAWEI_VISION -智慧屏
```

## 请求示例

1. 执行 `hcloud Meeting UpdateResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdateResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "expireDate": 1,
    "id": "value",
    "isDisabled": true,
    "type": "value"
  },
  "path": {
    "corp_id": "value"
  }
}
```

```bash
hcloud Meeting UpdateResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
