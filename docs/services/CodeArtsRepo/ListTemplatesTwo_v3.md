# ListTemplatesTwo

设置仓库是公开状态还是私有状态

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`PUT /v2/repositories/{{repository_uuid}}/template-status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_uuid
    required    string    path    仓库id
  --template_type
    required    string    body    模板类型
  --code_description
    optional    string    body    代码模板描述
  --code_title
    optional    string    body    代码模板名称
  --creator_name
    optional    string    body    创建者名称
  --entertype.[N]
    optional    array<string>    body    模板类型
  --languages.[N]
    optional    array<string>    body    模板语言
  --plateform.[N]
    optional    array<string>    body    模板平台
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListTemplatesTwo/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListTemplatesTwo/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "code_description": "value",
    "code_title": "value",
    "creator_name": "value",
    "entertype": [
      {}
    ],
    "languages": [
      {}
    ],
    "plateform": [
      {}
    ],
    "template_type": "value"
  },
  "path": {
    "repository_uuid": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListTemplatesTwo/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result
    string    响应结果
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": null,
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
