# DeleteIdP

删除身份提供商信息。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/mo/api/moauth/v1/idps/{name}"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`DELETE /mo/api/moauth/v1/idps/{{name}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    path    身份提供源名称
```

## 请求示例

```bash
hcloud ManageOneOCHCS DeleteIdP --cli-profile=profileName --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
