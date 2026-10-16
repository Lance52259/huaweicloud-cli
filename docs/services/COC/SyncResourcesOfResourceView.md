# SyncResourcesOfResourceView

同步CMDB跨账号资源视图。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/resource/views/{{id}}/sync`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    **参数解释**:
    视图ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    自定义生成，长度1~32之间。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud COC SyncResourcesOfResourceView --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    任务id。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "5055ea80-9e3b-45ca-ba3f-b9d0da40998e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
