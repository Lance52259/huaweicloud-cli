# DeleteRelease

删除指定模板实例

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`DELETE /cce/cam/v3/clusters/{{cluster_id}}/namespace/{{namespace}}/releases/{{name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CCE DeleteRelease/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    **参数解释**：
    删除模板实例的返回结果。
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
"\"Delete release test successfully.\""
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
