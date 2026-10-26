# ImportExtendPackage

导入扩展包。
|SLA项|定义|
|-----|-----|
|请求成功率| ≥99.9%|
|可用性|Tier 1|
|数据一致性|最终一致，不一致时长<1min|
|吞吐量|60次/分钟|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/moautoops/v1/extends/action/import`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --fileName
    required    string    query    包名，最大长度512。
  --ascFile
    optional    string    body    当上传文件时，该参数必填，表示上传的扩展包的签名文件，最大2M。
  --file
    optional    string    body    当上传文件时，该参数必填，表示上传的扩展包文件，最大2M。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ImportExtendPackage --cli-profile=profileName --fileName=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "detail": null,
  "message": null,
  "status": "200"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
