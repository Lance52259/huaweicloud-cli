# UploadSharpFile

上传shp文件，并获得这个shp文件的有效面积，用于Console询价。
重要：参考geojson.io的在线面积，shp输入要求WGS84，输出是用EPSG:4527 做面积计算，差异最小。后续统一到postgis上计算面积。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`POST /v1/map/order/sharpfile`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --[N]
    optional    array<string>    body    -
```

## 请求示例

1. 执行 `hcloud MapDS UploadSharpFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MapDS UploadSharpFile --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json

```

```bash
hcloud MapDS UploadSharpFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
