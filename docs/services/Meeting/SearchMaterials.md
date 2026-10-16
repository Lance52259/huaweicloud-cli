# SearchMaterials

分页查询信息窗素材。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/sss/materials`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --limit
    optional    integer    query    查询数量。
    默认值：10。
  --offset
    optional    integer    query    查询偏移量,若超过最大数量，则返回最后一页的数据。
    默认值：0。
  --searchKey
    optional    string    query    搜索条件。支持素材名称、更新人模糊搜索。
```

## 请求示例

1. 执行 `hcloud Meeting SearchMaterials --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchMaterials --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "searchKey": "value"
  }
}
```

```bash
hcloud Meeting SearchMaterials --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    页面起始页，从0开始。
  limit
    integer    每页显示的条目数量。
    默认值：10。
  count
    integer    总数量。
  data.[N].id
    string    素材ID。
  data.[N].lastUpdatedBy
    string    更新者。
  data.[N].updateTime
    integer    更新时间。
  data.[N].materialName
    string    素材名称。
  data.[N].materialResolution
    string    素材分辨率。
  data.[N].materialSizeStr
    string    素材大小（含单位）。
  data.[N].filePath
    string    素材云盘存储文件下载地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": {
    "filePath": "https://mock/download-file",
    "id": "835fe0052b2b4cc0ae1704fddad9e683",
    "lastUpdatedBy": "",
    "materialName": "test",
    "materialResolution": "",
    "materialSizeStr": "462.71KB",
    "updateTime": "1551755880176"
  },
  "limit": 5,
  "offset": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
