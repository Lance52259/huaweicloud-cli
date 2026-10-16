# ListProjectSets

查询工程集

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/test-suites`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询数量
  --offset
    optional    integer    query    查询偏移
```

## 请求示例

```bash
hcloud CPTS ListProjectSets --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    状态码
  message
    string    描述
  projects.[N].CreateTime
    string    创建时间
  projects.[N].UpdateTime
    string    更新时间
  projects.[N].description
    string    描述
  projects.[N].id
    integer    工程id
  projects.[N].name
    string    工程名字
  projects.[N].source
    integer    工程来源 0：PerfTest，2：CloudTest
  projects.[N].external_params
    object    外部参数
  projects.[N].variables_no_file.[N]
    array<string>    文件变量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "CPTS.00000000",
  "message": "success",
  "projects": [
    {
      "CreateTime": "2021-07-12T14:41:51+08:00",
      "UpdateTime": "2021-07-12T14:41:51+08:00",
      "description": "description",
      "external_params": {},
      "id": 1,
      "name": "name",
      "source": 0,
      "variables_no_file": []
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
