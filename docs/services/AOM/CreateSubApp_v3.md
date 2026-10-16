# CreateSubApp

该接口用于新增子应用。

- 云服务：AOM（AOM）
- 接口版本：v3
- 请求方式：`POST /v1/sub-applications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --model_id
    required    string    body    应用Id、子应用Id
  --model_type
    required    string    body    应用、子应用，取值：APPLICATION、SUB_APPLICATION
  --name
    required    string    body    子应用唯一标识
  --description
    optional    string    body    子应用描述
  --display_name
    optional    string    body    子应用节点显示名称
```

## 请求示例

1. 执行 `hcloud AOM CreateSubApp/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM CreateSubApp/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "display_name": "value",
    "model_id": "value",
    "model_type": "value",
    "name": "value"
  }
}
```

```bash
hcloud AOM CreateSubApp/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
{
  "id": "ebac72344bf24500b4f05651cf99e519"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
