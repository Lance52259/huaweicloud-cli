# UpdateTaskRuleset

修改任务规则集。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`PUT /v2/tasks/{{task_id}}/ruleset`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    任务ID
  --[N].if_use
    optional    string    body    任务语言和规则集的关系是否启用，1是启用，0是未启用
  --[N].language
    optional    string    body    规则集语言
  --[N].rule_set_id
    optional    string    body    规则集ID,通过调用ListTaskRuleset接口，根据响应参数中的template_id获得
  --[N].status
    optional    string    body    新/老数据表示，默认1
```

## 请求示例

1. 执行 `hcloud CodeArtsCheck UpdateTaskRuleset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck UpdateTaskRuleset --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "if_use": "value",
    "language": "value",
    "rule_set_id": "value",
    "status": "value"
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud CodeArtsCheck UpdateTaskRuleset --cli-profile=profileName --cli-jsonInput=request.json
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
