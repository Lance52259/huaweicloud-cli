# ShowAssociatedResourceOpenStatus

查询当前用户的关联资源标签继承能力的开通状态

- 云服务：TMS（TMS）
- 接口版本：v1
- 请求方式：`GET /v2/tms/associated-resources/status`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud TMS ShowAssociatedResourceOpenStatus --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    开通状态
  errors.[N].error_code
    string    错误码
  errors.[N].error_msg
    string    错误消息
  errors.[N].setting_name
    string    规则的配置名称
  errors.[N].region_id
    string    region的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "enabled"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
