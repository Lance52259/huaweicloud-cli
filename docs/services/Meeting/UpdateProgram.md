# UpdateProgram

更新信息窗节目。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/sss/programs/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --id
    required    string    path    节目ID。
  --programName
    required    string    body    节目名称。
  --programItemList.[N].materialId
    optional    string    body    素材ID。
  --programItemList.[N].playTime
    optional    integer    body    播放时长。
```

## 请求示例

1. 执行 `hcloud Meeting UpdateProgram --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdateProgram --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "programItemList": [
      {
        "materialId": "value",
        "playTime": 1
      }
    ],
    "programName": "value"
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud Meeting UpdateProgram --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
