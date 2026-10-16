# ShowCoreSpaceJob

查询服务异步任务的执行状态

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/spaces/{{space_id}}/job/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    **参数解释：**
    异步任务 ID，唯一标识一个异步任务。
    **约束限制：**
    仅支持字母、数字和中划线。
    **取值范围：**
    长度1-48字符。
    **默认取值：**
    不涉及。
  --space_id
    required    string    path    **参数解释：** 
    记忆库 ID，唯一标识一个记忆库，可以通过AgentArts智能体记忆库控制台或者记忆库查询接口获取。
    **约束限制：**
    仅支持字母、数字和中划线。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowCoreSpaceJob --cli-profile=profileName --job_id=value --space_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  body.id
    string    **参数解释：**
    异步任务 ID，唯一标识一个异步任务，可通过创建异步任务的接口返回获取。
    **取值范围：**
    不涉及。
  body.job_name
    string    **参数解释：**
    异步任务名称，标识任务的类型。
    **取值范围：**
    - create_space: 创建记忆库
    - update_network: 更新网络配置
  body.status
    string    **参数解释：**
    异步任务的当前执行状态。
    **取值范围：**
    - running: 执行中
    - success: 成功
    - failed: 失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": {
    "id": "string",
    "job_name": "string",
    "status": "running"
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 429）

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
