# SwitchTokenFromAuthui

刷新Token。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/authui/token"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /authui/token`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --ticket
    required    string    query    票据。
  --xrole
    required    string    query    用户ID。
  --projectName
    optional    string    query    工程名称。
```

## 请求示例

```bash
hcloud ManageOneOCHCS SwitchTokenFromAuthui --cli-profile=profileName --ticket=value --xrole=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
