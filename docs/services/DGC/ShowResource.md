# ShowResource

查询资源详情

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/resources/{{resource_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --resource_id
    required    string    path    资源id.
```

## 请求示例

```bash
hcloud DGC ShowResource --cli-profile=profileName --project_id=value --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    资源id
  name
    string    资源名称，只能包含英文字母、数字、中文字符、下划线或中划线。
  type
    string    资源类型:
      - archive: 压缩包
      - file: 文件
      - jar: jar文件
      - pyFile：python文件
  location
    string    资源文件所在OBS路径
  dependFiles.[N]
    array<string>    主Jar包所依赖的JAR包、properties文件
  desc
    string    资源描述
  directory
    string    资源所在目录
  dependPackages.[N].type
    string    文件类型
  dependPackages.[N].location
    string    文件路径
  jobRelation.[N].relationType
    string    依赖类型
  jobRelation.[N].taskName
    string    作业名称
  jobRelation.[N].taskId
    integer    作业ID
  jobRelation.[N].scriptName
    string    脚本名称
  jobRelation.[N].scriptId
    string    脚本ID
  jobRelation.[N].userName
    string    用户名
  jobRelation.[N].version
    integer    版本号
  jobRelation.[N].relationId
    string    依赖类型ID
  jobRelation.[N].deleted
    boolean    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
