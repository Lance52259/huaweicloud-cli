# UpdatePersonalTemplateState

根据用户提供的模板ID，启用或禁用智能信息个人模板。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`PUT /v1/aim/template-state/{{tpl_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tpl_id
    required    string    path    智能信息模板ID。
  --tpl_state
    optional    integer    body    状态。
    - 0：禁用
    - 1：启用
```

## 请求示例

```bash
hcloud KooMessage UpdatePersonalTemplateState --cli-profile=profileName --tpl_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求状态，固定200。
  message
    string    状态描述。
  data
    object    固定为null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": null,
  "message": "success",
  "status": "200"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
