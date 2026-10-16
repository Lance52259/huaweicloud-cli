# DeleteResourceViews

删除CMDB的跨账号资源管理视图。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`DELETE /v1/resource/views/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    视图ID。长度1~32之间。
```

## 请求示例

```bash
hcloud COC DeleteResourceViews --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    视图id。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "686b63cb101fbf1cdab37803"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
