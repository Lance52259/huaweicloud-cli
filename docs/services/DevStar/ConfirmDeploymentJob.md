# ConfirmDeploymentJob

部署任务执行变更人工审核，终止或者继续部署任务

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`POST /v1/applications/{{application_id}}/environments/{{environment_tag}}/confirm`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --application_id
    required    string    path    应用id
  --environment_tag
    required    string    path    环境标识
  --type
    optional    string    body    部署人工审核确认类型 stop终止部署 continue继续部署
```

## 请求示例

1. 执行 `hcloud DevStar ConfirmDeploymentJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar ConfirmDeploymentJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "type": "value"
  },
  "path": {
    "application_id": "value",
    "environment_tag": "value"
  }
}
```

```bash
hcloud DevStar ConfirmDeploymentJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.2002",
  "error_msg": "未知错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000001",
  "error_msg": "未识别到用户认证信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVSTAR.1034",
  "error_msg": "没有权限"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVSTAR.00001107",
  "error_msg": "环境信息不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
