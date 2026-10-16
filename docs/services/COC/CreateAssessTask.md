# CreateAssessTask

创建应用评估任务。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/assess-tasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_id
    required    string    body    应用ID
```

## 请求示例

```bash
hcloud COC CreateAssessTask --cli-profile=profileName --application_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    评估任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "AST202411061622185988b79d2e96fda4f59923634df625569b8"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
