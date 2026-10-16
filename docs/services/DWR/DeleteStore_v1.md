# DeleteStore

删除指定的知识仓实例。

- 云服务：DWR（DWR）
- 接口版本：v1
- 请求方式：`POST /v1/stores/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --store_name
    required    string    body    **参数解释：**
    知识仓实例名称，region内唯一。
    **约束限制：**
    长度范围为3到63个字符，支持小写字母、数字、中划线（-），第一个字符只能够是小写字母，中划线(-)不得出现在字符串末尾。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud DWR DeleteStore/v1 --cli-profile=profileName --store_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释：**
    返回码。参见错误码章节。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  message
    string    **参数解释：**
    描述信息
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.job_id
    string    **参数解释：**
    创建知识仓实例的任务id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "LMS.00000000",
  "data": {
    "job_id": "9b2bae4d-3f7e-43a5-acb7-a0b01cd23bee"
  },
  "message": "Request success, store is deleting"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "LMS.10002001",
  "message": "Store not found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
