# ListSpurPoints

获取单张图片里的所有刺点信息。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`POST /v1/real3d/spurs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --imageCode
    required    string    body    图片ID。
  --taskId
    required    string    body    刺点所属的任务ID。
  --limit
    optional    integer    body    分页大小。
  --offset
    optional    integer    body    偏移量。
```

## 请求示例

1. 执行 `hcloud KooMap ListSpurPoints --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap ListSpurPoints --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "imageCode": "value",
    "limit": 1,
    "offset": 1,
    "taskId": "value"
  }
}
```

```bash
hcloud KooMap ListSpurPoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  spurInfos.[N].imageCode
    string    图像ID。
  spurInfos.[N].id
    string    刺点ID。
  spurInfos.[N].taskId
    string    刺点所属任务ID。
  spurInfos.[N].pointWidth
    string    刺点在图片中的横向像素值。
  spurInfos.[N].pointHeight
    string    刺点在图片中的纵向像素值。
  spurInfos.[N].longitude
    string    像控点经度。
  spurInfos.[N].latitude
    string    像控点纬度。
  spurInfos.[N].height
    string    像控点高度。
  spurInfos.[N].accuracy
    string    像控点精度。
  page.offset
    integer    偏移量，表示从第几条数据开始查询。
  page.limit
    integer    每页包含的查询记录数量。
  page.total
    integer    符合查询条件的记录总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page": {
    "limit": 10,
    "offset": -1,
    "total": 3
  },
  "spurInfos": [
    {
      "accuracy": "0.05",
      "height": "37.884999999999998",
      "id": "1676151290921086976",
      "imageCode": "1674019035390013440",
      "latitude": "22.876653471049696",
      "longitude": "113.87890565212626",
      "pointHeight": "5433.04541",
      "pointWidth": "7864.08984",
      "taskId": "db554dbd410f4c53a2118c6e34a31eb0"
    },
    {
      "accuracy": "0.05",
      "height": "37.976999999999997",
      "id": "1674395911112953856",
      "imageCode": "1674019035390013440",
      "latitude": "22.8771672263087",
      "longitude": "113.8800482786927",
      "pointHeight": "2941.47803",
      "pointWidth": "9274.5957",
      "taskId": "db554dbd410f4c53a2118c6e34a31eb0"
    },
    {
      "accuracy": "0.05",
      "height": "37.884999999999998",
      "id": "1674394962671767552",
      "imageCode": "1674019035390013440",
      "latitude": "22.876653471049696",
      "longitude": "113.87890565212626",
      "pointHeight": "5433.04541",
      "pointWidth": "7864.08984",
      "taskId": "db554dbd410f4c53a2118c6e34a31eb0"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
