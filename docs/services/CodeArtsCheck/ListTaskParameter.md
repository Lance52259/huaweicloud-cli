# ListTaskParameter

任务配置检查参数

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/tasks/{{task_id}}/config-parameters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
  --check_id
    required    integer    body    检查工具ID
  --language
    required    string    body    规则集语言
  --ruleset_id
    required    string    body    规则集ID
  --status
    required    string    body    off：关闭，on：开启
  --task_check_settings.[N].cfg_key
    required    string    body    检查参数对应的key值
  --task_check_settings.[N].status
    required    string    body    参数状态
  --task_check_settings.[N].cfg_value
    optional    string    body    检查参数值
```

## 请求示例

1. 执行 `hcloud CodeArtsCheck ListTaskParameter --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck ListTaskParameter --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "check_id": 1,
    "language": "value",
    "ruleset_id": "value",
    "status": "value",
    "task_check_settings": [
      {
        "cfg_key": "value",
        "cfg_value": "value",
        "status": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud CodeArtsCheck ListTaskParameter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
