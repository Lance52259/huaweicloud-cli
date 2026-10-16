# BatchUpdateServersName

批量修改弹性云服务器信息。
当前仅支持批量修改云服务器名称，一次最多可以修改1000台。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/cloudservers/server-name`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    弹性云服务器修改后的名称。
    
    规则如下：
    
    只能允许包含中文汉字、大小写字母、数字及 "-" 、 "_" 、"." 等特殊字符，长度限制在64个字符以内。
    
    批量修改弹性云服务器名称时，名不会自动按序增加数字尾缀。例如： 三个ECS的名称为test_0001，test_0002，test_0003，批量修改云服务器名称为develop，则修改后3个云服务器名称为develop，develop，develop。
  --servers.[N].id
    required    string    body    云服务器ID。
  --dry_run
    optional    boolean    body    是否只预检此次请求。
    
    - true：发送检查请求，不会修改云服务器名称。检查项包括是否填写了必需参数、请求格式、业务限制。如果检查不通过，则返回对应错误。如果检查通过，则返回正常响应信息。
    - false：发送正常请求，通过检查后并且执行修改云服务器名称的请求。
    
    默认值：false
```

## 请求示例

```bash
hcloud ECS BatchUpdateServersName --cli-profile=profileName --project_id=value --name=value --servers.[N].id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  response.[N].id
    string    云服务器ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "response": [
    {
      "id": "616fb98f-46ca-475e-917e-2563e5a8cd19"
    },
    {
      "id": "516fb98f-46ca-475e-917e-2563e5a8cd12"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
