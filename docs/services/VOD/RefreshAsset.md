# RefreshAsset

媒资状态为完成态、删除态、发布态，可通过指定媒资ID或URL向CDN进行刷新。将CDN节点缓存的资源强制过期，用户下次访问时CDN将回源获取最新的资源返回给用户，同时将新的资源缓存到CDN节点。单租户每天最多刷新1000个。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/asset/refresh`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --asset_id_list.[N]
    optional    array<string>    body    完成态、删除态、发布态的媒资ID列表，一次性最多刷新10个媒资ID。
  --urls.[N]
    optional    array<string>    body    完成态、删除态、发布态的播放URL列表，一次性最多刷新10个URL。
    单个URL的长度不能超过10240。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VOD RefreshAsset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD RefreshAsset --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asset_id_list": [
      {}
    ],
    "urls": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VOD RefreshAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  task_id
    string    刷新任务ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "task_id": "5199337c31c8e4622f1590735b13a263"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
