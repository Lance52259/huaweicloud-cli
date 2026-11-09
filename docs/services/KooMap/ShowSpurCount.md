# ShowSpurCount

根据像控点信息，查询该像控点在图片上已刺点数量，数量等同于已刺点图片的张数。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`POST /v1/real3d/spur/count`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud KooMap ShowSpurCount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap ShowSpurCount --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "accuracy": "string",
    "height": "string",
    "latitude": "string",
    "longitude": "string",
    "taskId": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMap ShowSpurCount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
