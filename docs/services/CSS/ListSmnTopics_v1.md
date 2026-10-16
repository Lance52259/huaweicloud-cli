# ListSmnTopics

该接口用于获取智能运维告警可用的SMN主题。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/domains/{{domain_id}}/ai-ops/smn-topics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    required    string    path    域账号ID。
```

## 请求示例

```bash
hcloud CSS ListSmnTopics/v1 --cli-profile=profileName --project_id=value --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topicsName.[N]
    array<string>    主题名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "topicsName": [
    "aiops-test"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
