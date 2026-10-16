# DeleteAddonInstance

删除插件实例的功能。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`DELETE /api/v3/addons/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    **参数解释**：
    插件实例ID。
    **约束限制**：
    不涉及
    **取值范围**：
    UUID格式，长度范围1~255位。
    **默认取值**：
    不涉及
  --cluster_id
    optional    string    query    **参数解释**：
    集群ID（废弃中），获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    UUID格式
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CCE DeleteAddonInstance/v3 --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    **参数解释**：
    删除插件实例的返回结果。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"\"success\""
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
