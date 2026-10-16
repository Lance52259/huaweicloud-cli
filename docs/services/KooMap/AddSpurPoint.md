# AddSpurPoint

用户选择生产资料列表中的像控点信息，并在图片中标记出来的过程叫做刺点。该接口用来在图片上新增刺点，刺点的具体信息包括： 
- 像控点的经度、纬度、高度及精度信息。
- 刺点所在的图片ID，以及在图片中的像素点位置信息，包括横向和纵向像素值。
- 刺点所属的任务ID信息。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`POST /v1/real3d/spur`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --accuracy
    required    string    body    像控点精度。范围：(0, 100)。
  --height
    required    string    body    像控点高度。范围：[-10000000, 10000000]。
  --imageCode
    required    string    body    图片ID。
  --latitude
    required    string    body    像控点纬度。范围：[-10000000, 10000000]。
  --longitude
    required    string    body    像控点经度。范围：[-10000000, 10000000]。
  --pointHeight
    required    string    body    刺点在图片中的纵向像素值，以分块左上角为原点，不能超过图片范围。
  --pointWidth
    required    string    body    刺点在图片中的横向像素值，以分块左上角为原点，不能超过图片范围。
  --taskId
    required    string    body    刺点所属任务ID。
```

## 请求示例

1. 执行 `hcloud KooMap AddSpurPoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap AddSpurPoint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "accuracy": "value",
    "height": "value",
    "imageCode": "value",
    "latitude": "value",
    "longitude": "value",
    "pointHeight": "value",
    "pointWidth": "value",
    "taskId": "value"
  }
}
```

```bash
hcloud KooMap AddSpurPoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  imageCode
    string    图像ID。
  id
    string    刺点ID。
  taskId
    string    刺点所属任务ID。
  pointWidth
    string    刺点在图片中的横向像素值。
  pointHeight
    string    刺点在图片中的纵向像素值。
  longitude
    string    像控点经度。
  latitude
    string    像控点纬度。
  height
    string    像控点高度。
  accuracy
    string    像控点精度。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
