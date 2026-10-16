# DownloadSdkDemoProject

下载api示例代码工程

- 云服务：APIExplorer（APIExplorer）
- 接口版本：v1
- 请求方式：`GET /v1/sdk-demo/projects/download`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --file_name
    required    string    query    示例代码工程压缩包文件名
```

## 请求示例

```bash
hcloud APIExplorer DownloadSdkDemoProject --cli-profile=profileName --file_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIEXPLORER.1000",
  "error_msg": "The system is busy. Please try again later"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIEXPLORER.1041",
  "error_msg": "resource does not exist"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
