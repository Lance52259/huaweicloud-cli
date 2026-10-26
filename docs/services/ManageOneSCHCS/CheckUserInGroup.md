# CheckUserInGroup

该接口查询某用户是否属于某用户组的功能。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`HEAD /v3/groups/{{group_id}}/users/{{user_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    string    path    用户组的ID。
  --user_id
    required    string    path    用户的ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS CheckUserInGroup --cli-profile=profileName --group_id=value --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
