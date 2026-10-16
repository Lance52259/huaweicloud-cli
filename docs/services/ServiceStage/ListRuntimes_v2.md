# ListRuntimes

此API用来获取所有支持应用组件运行时类型。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cas/metadata/runtimes`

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
hcloud ServiceStage ListRuntimes/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  runtimes
    array    运行时列表。
  runtimes.container_default_port
    integer    容器默认端口。
  runtimes.display_name
    string    显示名称。
  runtimes.type_desc
    string    类型描述。
  runtimes.type_name
    string    类型名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "runtimes": [
    {
      "container_default_port": 8080,
      "display_name": "Java 8",
      "type_desc": "Java 8 runtime server",
      "type_name": "Java8"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
