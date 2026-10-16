# StartItemCheck

启动单检查项检查

- 云服务：OA（OA）
- 接口版本：v3
- 请求方式：`POST /v3/optimization-advisor/item-check/start`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --check_item_id
    optional    string    body    检查项编码
  --check_num
    optional    string    body    检查记录编码
```

## 请求示例

```bash
hcloud OA StartItemCheck --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    状态码
  error_msg
    string    响应信息
  data
    string    检查项ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "asdsarrwe123gsdad"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
