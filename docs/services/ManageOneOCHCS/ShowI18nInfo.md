# ShowI18nInfo

查询国际化信息。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/v1.0/{projectId}/{x-language}"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/ns-i18n`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowI18nInfo --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "SYS.ECS": "XXX",
  "SYS.ECS.cpu_usage": "XXX",
  "SYS.ECS.cpu_usage.description": "Specifies the CPU usage in idle state of the monitored object.",
  "SYS.ECS.cpu_usage.priority": 2,
  "SYS.ECS.cpu_usage.unit": "%",
  "SYS.ECS.instance_id": "XXX",
  "SYS.ECS.instance_id.active": "XX",
  "SYS.ECS.instance_id.active.class": "active",
  "SYS.ECS.shortServiceName": "ECS"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
