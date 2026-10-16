# UpdatePublication

修改信息窗发布。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/sss/publications/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --id
    required    string    path    发布ID。
  --deptList.[N]
    required    array<string>    body    发布到部门编码列表。
  --deviceList.[N]
    required    array<string>    body    发布到设备用户ID列表。
  --endTime
    required    integer    body    结束时间。
  --publishName
    required    string    body    发布名称。
  --startTime
    required    integer    body    开始时间。
  --programList.[N]
    optional    array<string>    body    发布节目ID列表。
```

## 请求示例

1. 执行 `hcloud Meeting UpdatePublication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdatePublication --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "deptList": [
      {}
    ],
    "deviceList": [
      {}
    ],
    "endTime": 1,
    "programList": [
      {}
    ],
    "publishName": "value",
    "startTime": 1
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud Meeting UpdatePublication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
