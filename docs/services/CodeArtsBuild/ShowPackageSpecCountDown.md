# ShowPackageSpecCountDown

获取套餐临期信息。

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v2/resource/countdown`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --reminder_day
    required    string    body    **参数解释**：
    提醒日期。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --resource_id
    required    string    body    **参数解释**：
    资源id。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --service_type
    required    string    body    **参数解释**：
    服务类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowPackageSpecCountDown --cli-profile=profileName --reminder_day=value --resource_id=value --service_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    接口响应状态。
    **取值范围**：
    ● success：表示接口调用成功。
    ● fail：表示接口调用失败。
  error
    object    错误
  result.[N].service_type
    string    服务类型
  result.[N].resource_id
    string    资源编号
  result.[N].resource_name
    string    资源名称
  result.[N].resource_type
    string    资源类型
  result.[N].resource_spec_code
    string    资源规格
  result.[N].tips.summary.status
    integer    状态
  result.[N].tips.summary.next_action
    integer    下一个活动日
  result.[N].tips.summary.next_action_remain_day
    integer    下一个活动日剩余时间
  result.[N].tips.summary.next_action_url
    string    名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": [
    {
      "resource_id": "cf5d89cf3c6c4c53a1e92897ccc88012",
      "resource_name": "CodeArts Build Parallel (X86, 2U8G)",
      "resource_spec_code": "devcloud.cloudbuild.cbhost.x86.2u8g",
      "resource_type": "hws.resource.type.dev.codeci",
      "service_type": null,
      "tips": {
        "summary": {
          "next_action": 0,
          "next_action_remain_day": 18,
          "next_action_url": "https://account.huawei.com/usercenter/",
          "status": 2
        }
      }
    }
  ],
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
