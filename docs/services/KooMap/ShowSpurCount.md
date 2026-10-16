# ShowSpurCount

根据像控点信息，查询该像控点在图片上已刺点数量，数量等同于已刺点图片的张数。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`POST /v1/real3d/spur/count`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --accuracy
    required    string    body    像控点精度。范围：(0, 100)。
  --height
    required    string    body    像控点高度。要求为WGS84地理坐标系。
  --latitude
    required    string    body    像控点纬度。要求为WGS84地理坐标系。
  --longitude
    required    string    body    像控点经度。要求为WGS84地理坐标系。
  --taskId
    required    string    body    任务ID
```

## 请求示例

1. 执行 `hcloud KooMap ShowSpurCount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap ShowSpurCount --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "accuracy": "value",
    "height": "value",
    "latitude": "value",
    "longitude": "value",
    "taskId": "value"
  }
}
```

```bash
hcloud KooMap ShowSpurCount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    像控点在图片上已刺点的数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 6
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
