# UpdateAlarmConfig

设置告警配置

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`POST /v1/cnad/alarm-config`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --topic_urn
    required    string    body    SMN的topic urn
```

## 请求示例

```bash
hcloud AAD UpdateAlarmConfig/v1 --cli-profile=profileName --topic_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topic_urn
    string    SMN的topic urn
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "topic_urn": "urn:smn:cn-north-7:4229e3e5b9014d978b208b971f2e0e0c:DDos_test"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
