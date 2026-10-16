# UpdateInstanceConfigurations

修改指定实例的参数。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --parameter_values.{*}
    required    string    body    参数名和参数值映射关系。用户可以基于默认参数模板的参数，自定义的参数值。不传入该参数，则保持原参数信息。
```

## 请求示例

```bash
hcloud GaussDB UpdateInstanceConfigurations --cli-profile=profileName --project_id=value --instance_id=value --parameter_values.{*}=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    修改指定实例参数的任务ID。
  restart_required
    boolean    是否需要重启。
    
    - true：是。
    - false：否。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "e5d698a9-d8db-47d2-bf75-3c9018f72b6f",
  "restart_required": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
