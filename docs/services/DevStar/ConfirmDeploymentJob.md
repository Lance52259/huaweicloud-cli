# ConfirmDeploymentJob

部署任务执行变更人工审核，终止或者继续部署任务

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`POST /v1/applications/{{application_id}}/environments/{{environment_tag}}/confirm`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DevStar ConfirmDeploymentJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar ConfirmDeploymentJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DevStar ConfirmDeploymentJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
