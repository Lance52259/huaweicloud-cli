# DebugRule

规则调试

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/link/instances/{{instance_id}}/rule-test`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --test_data
    optional    string    body    测试的被规则执行的数据
  --test_rule_express
    optional    string    body    测试的规则
```

## 请求示例

```bash
hcloud ROMA DebugRule --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  test_result
    string    规则测试输出结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "test_result": "\"{\"0\"：\"1\"}\""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
