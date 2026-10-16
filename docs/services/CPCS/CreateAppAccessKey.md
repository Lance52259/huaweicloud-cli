# CreateAppAccessKey

创建访问密钥

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dew/cpcs/apps/{{app_id}}/access-keys`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    应用ID
  --key_name
    required    string    body    访问密钥名称
  --access_key
    optional    string    body    访问密钥ak，默认为空，系统自动生成
  --secret_key
    optional    string    body    访问密钥sk，默认为空，系统自动生成
```

## 请求示例

1. 执行 `hcloud CPCS CreateAppAccessKey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS CreateAppAccessKey --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_key": "value",
    "key_name": "value",
    "secret_key": "value"
  },
  "path": {
    "app_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CPCS CreateAppAccessKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_key_id
    string    访问密钥的id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_key_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
