# DeleteForwardingConfig

根据转发配置的唯一ID（forwarding_config_id）删除数据转发配置，删除后配置中订阅的topic消息将不会被转发至brokers。

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/forwarding-configs/{{forwarding_config_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和连接符（-）的组合，长度36。
  --forwarding_config_id
    required    string    path    **参数说明**：转发配置的唯一ID。
  --forwarding_type
    required    string    query    **参数说明**：转发配置的类型。
    
    **取值范围**：当前仅支持“kafka，mrskafka”。
```

## 请求示例

```bash
hcloud DRIS DeleteForwardingConfig --cli-profile=profileName --project_id=value --forwarding_config_id=value --forwarding_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
