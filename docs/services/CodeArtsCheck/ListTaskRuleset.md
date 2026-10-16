# ListTaskRuleset

查询任务的已选规则集列表。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks/{{task_id}}/rulesets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
```

## 请求示例

```bash
hcloud CodeArtsCheck ListTaskRuleset --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].template_id
    string    规则集id
  [N].language
    string    规则集语言
  [N].template_name
    string    规则集名称
  [N].type
    string    规则集状态optional：可选，selected：已选
  [N].status
    string    规则集属性0 是默认用户规则集,1 是系统默认规则集
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "language": "Java",
    "status": "0",
    "template_id": "396e1c2511744f6fa199d33b26038edd",
    "template_name": "Java_cmetrics",
    "type": "selected"
  },
  {
    "language": "html",
    "status": "1",
    "template_id": "4e988c481b4c46d0a3297fbe343a662d",
    "template_name": "通用检查规则集",
    "type": "optional"
  }
]
```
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
