# CreateResourceTags

添加资源标签。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/resources/{{resource_id}}/tags`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_id
    required    string    path    **参数解释：**
    资源ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    标签对应的资源id。
    **默认取值：**
    不涉及。
  --tags.[N].key
    required    string    body    **参数解释：**
    标签键。
    **取值范围：**
    不涉及。
  --tags.[N].value
    required    string    body    **参数解释：**
    标签值。
    **取值范围：**
    不涉及。
```

## 请求示例

```bash
hcloud COC CreateResourceTags --cli-profile=profileName --resource_id=value --tags.[N].key=value --tags.[N].value=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    **参数解释：**
    标签id。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "6805f787eac07d54601ab7d7"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
