# DeleteGroupMergeRequestApproverSetting

删除代码组合并请求审核配置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`DELETE /v4/groups/{{group_id}}/approver-settings/{{setting_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    integer    path    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
    **默认取值：**
    不涉及。
  --setting_id
    required    integer    path    **参数解释：**
    合并请求审核设置id。
```

## 请求示例

```bash
hcloud CodeArtsRepo DeleteGroupMergeRequestApproverSetting/v4 --cli-profile=profileName --group_id=1 --setting_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CH.00405030",
  "error_msg": "删除配置错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
