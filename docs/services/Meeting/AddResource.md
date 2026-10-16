# AddResource

企业新增资源发放。该接口同时支持修改，带resourceId后会判断该资源是否存在，存在即修改（支持修改的参数见修改接口），否则按新增处理。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/dcs/sp/corp/{{corp_id}}/resource`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --corp_id
    required    string    path    企业id
  --[N].count
    optional    integer    body    资源数量。
  --[N].expireDate
    optional    integer    body    到期时间,utc时间戳。
  --[N].id
    optional    string    body    资源标识，不携带则后台自动生成。
  --[N].type
    optional    string    body    资源类型。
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
    - IDEA_HUB   - ideahub
  --[N].typeId
    optional    string    body    类型标识，比如资源类型为vmr，vmr又分为5方，10方等，该参数为vmrPkgId，用来区分子类别，详见如下：
    - vmr10:ff808081699b56d40169c410d5080179
    - vmr50:ff808081699b56cb0169c411a0980152
    - vmr100:ff808081699b56cb0169c41167850151
    - vmr200:ff808081699b56d40169c410913d0178
    - vmr25:ff808081699b56d40169c4111fe5017a
    - vmr300:ff8080816b9ec3ab016bdff237962e83
    - vmr400:ff8080816b9ec475016bdff37efc279f
    - vmr500:ff8080816b9ec3ab016bdff338542e84
```

## 请求示例

1. 执行 `hcloud Meeting AddResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting AddResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "count": 1,
    "expireDate": 1,
    "id": "value",
    "type": "value",
    "typeId": "value"
  },
  "path": {
    "corp_id": "value"
  }
}
```

```bash
hcloud Meeting AddResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
