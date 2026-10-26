# UploadSharpFile

上传shp文件，并获得这个shp文件的有效面积，用于Console询价。
重要：参考geojson.io的在线面积，shp输入要求WGS84，输出是用EPSG:4527 做面积计算，差异最小。后续统一到postgis上计算面积。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`POST /v1/map/order/sharpfile`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --[N]
    optional    array<string>    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MapDS UploadSharpFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MapDS UploadSharpFile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json

```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MapDS UploadSharpFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
