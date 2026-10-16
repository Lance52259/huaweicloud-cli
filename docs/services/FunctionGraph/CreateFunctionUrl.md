# CreateFunctionUrl

创建函数URL

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/function-url`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --auth_type
    required    string    body    函数URL鉴权方式
  --cors.is_cors
    optional    boolean    body    是否支持跨域
```

## 请求示例

```bash
hcloud FunctionGraph CreateFunctionUrl --cli-profile=profileName --project_id=value --function_urn=value --auth_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  auth_type
    string    函数URL鉴权方式
  cors.is_cors
    boolean    是否支持跨域
  function_url
    string    函数URL地址
  create_time
    string    函数URL创建时间
  last_modified_time
    string    函数URL上次修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auth_type": "",
  "cors": {
    "is_cors": false
  },
  "create_time": "",
  "function_url": "",
  "last_modified_time": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
