# ListControls

列出RGC服务里所有的预置控制策略。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/governance/controls`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    分页页面的最大值。
  --marker
    optional    string    query    页面标记。
```

## 请求示例

```bash
hcloud RGC ListControls --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "controls": [
    {
      "behavior": "string",
      "control_objective": "string",
      "description": "控制策略ID。",
      "framework": [
        "string"
      ],
      "guidance": "string",
      "identifier": "string",
      "implementation": "string",
      "name": "string",
      "owner": "string",
      "release_date": "2023-11-21T06:54:43.941Z",
      "resource": [
        "string"
      ],
      "service": "string",
      "severity": "string",
      "version": "string"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  }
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
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
