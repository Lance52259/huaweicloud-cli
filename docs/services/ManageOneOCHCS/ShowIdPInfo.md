# ShowIdPInfo

查询身份提供商。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/mo/api/moauth/v1/idps/LOCAL"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /mo/api/moauth/v1/idps/{{name}}`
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
hcloud ManageOneOCHCS ShowIdPInfo --cli-profile=profileName --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "createdTime": "2023-10-26T03:11:58Z",
  "description": "test",
  "enabled": false,
  "id": "f938c199-fc5a-4395-3905-5e005b3c23b5",
  "name": "testcas",
  "orgId": "_default",
  "orgName": "_default",
  "protocol": "CAS 2.0",
  "sequence": 107,
  "type": 1,
  "updateTime": "2023-10-26T03:11:58Z"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
