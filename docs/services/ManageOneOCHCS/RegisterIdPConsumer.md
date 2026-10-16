# RegisterIdPConsumer

登记/注销身份提供商使用者。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/mo/api/moauth/v1/idps/{name}/registry"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /mo/api/moauth/v1/idps/{{name}}/registry`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    path    身份提供源名称
  --eventEnable
    optional    string    body    是否发布IDP登记事件。
  --register
    optional    string    body    注册/注销。
  --subjectId
    optional    string    body    使用者id。
  --subjectSequence
    optional    string    body    使用者序号。
  --subjectType
    optional    string    body    使用者类型。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS RegisterIdPConsumer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RegisterIdPConsumer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "eventEnable": "value",
    "register": "value",
    "subjectId": "value",
    "subjectSequence": "value",
    "subjectType": "value"
  },
  "path": {
    "name": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS RegisterIdPConsumer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
