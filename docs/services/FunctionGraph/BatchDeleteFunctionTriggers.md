# BatchDeleteFunctionTriggers

删除指定函数所有触发器设置。

在提供函数版本且非latest的情况下，删除对应函数版本的触发器。
在提供函数别名的情况下，删除对应函数别名的触发器。
在不提供函数版本（也不提供别名）或版本为latest的情况下，删除该函数所有的触发器（包括所有版本和别名）。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/fgs/triggers/{{function_urn}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
```

## 请求示例

```bash
hcloud FunctionGraph BatchDeleteFunctionTriggers --cli-profile=profileName --project_id=value --function_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
