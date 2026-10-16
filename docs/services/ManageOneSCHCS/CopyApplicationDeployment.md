# CopyApplicationDeployment

复制应用部署。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/application/v3.0/applications/{{application_id}}/deployments/{{id}}/duplicate`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --application_id
    required    string    path    应用ID。
  --id
    required    string    path    应用部署ID。
  --name
    optional    string    body    部署名。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CopyApplicationDeployment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CopyApplicationDeployment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "name": "value"
  },
  "path": {
    "application_id": "value",
    "id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CopyApplicationDeployment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "70a18212-d387-4787-99dc-425e0ee74c16",
  "name": "deployment_copy11"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
