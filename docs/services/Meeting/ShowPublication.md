# ShowPublication

根据ID获取发布详情。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/sss/publications/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --id
    required    string    path    发布ID。
```

## 请求示例

```bash
hcloud Meeting ShowPublication --cli-profile=profileName --X-Access-Token=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    发布ID。
  lastUpdatedBy
    string    更新者。
  createTime
    integer    创建时间。
  updateTime
    integer    更新时间。
  publishName
    string    发布名称。
  publishScope
    string    发布范围。
  startTime
    integer    开始时间。
  endTime
    integer    结束时间。
  publishStatus
    string    根据当前时间确定发布状态。
    - NOT_ONLINE-未上线
    - PUBLISHING-发布中
    - ALREADY_OFFLINE-已下线
  programList.[N].id
    string    节目ID。
  programList.[N].lastUpdatedBy
    string    更新者。
  programList.[N].updateTime
    integer    更新时间。
  programList.[N].programName
    string    节目名称。
  programList.[N].materialSizeStr
    string    节目的总素材大小（含单位）。
  programList.[N].playTime
    integer    节目的总播放时长，单位秒。
  deptList.[N].deptCode
    string    部门编码。
  deptList.[N].deptName
    string    部门名称。
  deviceList.[N].deviceUserId
    string    设备用户ID。
  deviceList.[N].deviceName
    string    设备名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "createTime": 1593538210692,
  "deptList": [
    {
      "deptCode": "SZ1mBIAdBP",
      "deptName": null
    }
  ],
  "deviceList": [
    {
      "deviceName": null,
      "deviceUserId": "B6l75EEqjh"
    }
  ],
  "endTime": 253402271999000,
  "id": "bfccb099e6e34dca95f72c1404c68cd9",
  "lastUpdatedBy": "",
  "programList": [
    {
      "id": "f7350ac9a4aa41beac142dd588f39fbe",
      "lastUpdatedBy": "",
      "materialSizeStr": "462.71KB",
      "playTime": 10,
      "programName": "c5bc3AwzNr",
      "updateTime": 1593538210605
    }
  ],
  "publishName": "NZmsGuY4J6",
  "publishScope": "",
  "publishStatus": "PUBLISHING",
  "startTime": 0,
  "updateTime": 1593538210692
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
