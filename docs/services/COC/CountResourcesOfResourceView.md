# CountResourcesOfResourceView

查询CMDB跨账号资源视图聚合的资源总数。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/resource/views/resources/count`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --view_id
    required    string    query    **参数解释：**
    视图ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义生成 长度1~32之间。
    **默认取值：**
    不涉及。
  --provider
    optional    string    query    **参数解释：**
    云服务名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，可选esc，cce等资源。
    **默认取值：**
    不涉及。
  --type
    optional    string    query    **参数解释：**
    资源类型名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，云资源类型。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud COC CountResourcesOfResourceView --cli-profile=profileName --view_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    integer    **参数解释：**
    云资源数量。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
