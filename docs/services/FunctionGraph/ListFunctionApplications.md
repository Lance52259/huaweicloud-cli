# ListFunctionApplications

查询应用程序列表（该功能目前仅支持华北-北京四、华东-上海一）

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/applications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    string    query    本次查询最大返回的数据条数，最大值500，默认值100
  --marker
    optional    string    query    本次查询起始位置，默认值0
```

## 请求示例

```bash
hcloud FunctionGraph ListFunctionApplications --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  applications.[N].id
    string    应用id
  applications.[N].name
    string    应用名称
  applications.[N].status
    string    应用状态
  applications.[N].last_modified_time
    integer    最后修改时间
  applications.[N].description
    string    应用描述
  next_marker
    integer    下次读取位置
  count
    integer    应用程序总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "applications": [
    {
      "description": "test function application",
      "id": "a2685d64-9bf6-481d-8845-0482271f99cc",
      "last_modified_time": 1699320954910,
      "name": "testApplication",
      "status": "repoFail"
    }
  ],
  "count": 1,
  "next_marker": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
