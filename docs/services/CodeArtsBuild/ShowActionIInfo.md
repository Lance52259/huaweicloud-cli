# ShowActionIInfo

任务执行后获取构建日志

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/log/stage/page`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --build_no
    required    integer    query    构建任务的构建编号，从1开始，每次构建递增1
  --end_offset
    required    integer    query    **参数解释**：
    结束偏移量，表示查询到此结束。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能使用数字，大于等于0。
  --job_id
    required    string    query    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
  --start_offset
    required    integer    query    **参数解释**：
    起始偏移量，表示从此开始查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能使用数字，大于等于0。
  --sort
    optional    string    query    **参数解释**：
    排序方式。
    **约束限制**：
    不涉及。
    **取值范围**：
    AES|DESC。
```

## 请求示例

1. 执行 `hcloud CodeArtsBuild ShowActionIInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild ShowActionIInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "build_no": 1,
    "end_offset": 1,
    "job_id": "value",
    "sort": "value",
    "start_offset": 1
  }
}
```

```bash
hcloud CodeArtsBuild ShowActionIInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.has_more
    boolean    **参数解释**：
    是否还有剩余日志标识。
    **约束限制**：
    不涉及。
    **取值范围**：
    true或false。
    **默认取值**：
    不涉及。
  result.start_offset
    string    **参数解释**：
    日志查询起始偏移量。
    **约束限制**：
    不涉及。
    **取值范围**：
    数字组成。
    **默认取值**：
    不涉及。
  result.end_offset
    string    **参数解释**：
    日志查询结束偏移量。
    **约束限制**：
    不涉及。
    **取值范围**：
    数字组成。
    **默认取值**：
    不涉及。
  result.log
    string    **参数解释**：
    返回日志内容，可能会空，请再次请求。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  result.location
    string    **参数解释**：
    日志来源。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "end_offset": 24351,
    "has_more": false,
    "location": "jenkins",
    "log": "[2025/06/26 14:23:32.169 GMT+08:00] [INFO] [代码检出:external_pre_checkout] : 该步骤开始执行\n[2025/06/26 14:23:32.172 GMT+08:00]...",
    "start_offset": 0
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
