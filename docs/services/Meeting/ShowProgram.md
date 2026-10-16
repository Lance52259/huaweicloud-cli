# ShowProgram

根据ID获取节目详情。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/sss/programs/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --id
    required    string    path    节目ID。
```

## 请求示例

```bash
hcloud Meeting ShowProgram --cli-profile=profileName --X-Access-Token=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    节目ID。
  lastUpdatedBy
    string    更新者。
  updateTime
    integer    更新时间。
  programName
    string    节目名称。
  materialSizeStr
    string    节目的总素材大小（含单位）。
  playTime
    integer    节目的总播放时长，单位秒。
  programItemList.[N].materialId
    string    素材ID。
  programItemList.[N].materialName
    string    素材名称。
  programItemList.[N].filePath
    string    素材云盘文件下载路径。
  programItemList.[N].playTime
    integer    播放时长。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "0b95f012274443a1bb0a223c131284a6",
  "lastUpdatedBy": "",
  "materialSizeStr": "462.71KB",
  "playTime": 10,
  "programItemList": [
    {
      "filePath": "https://mock/download-file",
      "materialId": "c704066824c74dd79afc2e66f433b186",
      "materialName": "20200616165610218test_upload_material",
      "playTime": 10
    }
  ],
  "programName": "LhL85eKrB9",
  "updateTime": 1593538299852
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
