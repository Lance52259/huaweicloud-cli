# SubscribeApp

订阅应用

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/apps/subscribe`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --asset_id
    required    string    body    资产id。长度1-128，只能包含字母、数字、下划线和中划线
  --asset_version
    required    string    body    资产版本。长度1-128，字母或数字开头，后面跟小写字母、数字、小数点、斜杠、下划线或中划线
  --destination_app_name
    required    string    body    目标应用名称 取值范围：长度为[1,56]，以大小写字母开头，允许出现中划线(-)、下划线(_)、小写字母和数字，且必须以大小写字母或数字结尾。
  --destination_app_version
    required    string    body    目标应用版本。取值范围：长度[1,24]，以小写字母或数字或大写字母开头，允许出现中划线，必须以小写字母或数字或大写字母结尾。
```

## 请求示例

1. 执行 `hcloud eiHealth SubscribeApp/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth SubscribeApp/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_id": "value",
    "asset_version": "value",
    "destination_app_name": "value",
    "destination_app_version": "value"
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth SubscribeApp/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    应用id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
