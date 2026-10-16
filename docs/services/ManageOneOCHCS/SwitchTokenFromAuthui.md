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

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
