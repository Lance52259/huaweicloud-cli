# UpdateResource

修改资源

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/resources/{{resource_id}}`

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
  --dependFiles.[N]
    optional    array<string>    body    主Jar包所依赖的JAR包、properties文件
  --dependPackages.[N].location
    optional    string    body    文件路径
  --dependPackages.[N].type
    optional    string    body    文件类型
  --desc
    optional    string    body    资源描述
  --directory
    optional    string    body    资源所在目录
  --id
    optional    string    body    资源id
  --jobRelation.[N].deleted
    optional    boolean    body    -
  --jobRelation.[N].relationId
    optional    string    body    依赖类型ID
  --jobRelation.[N].relationType
    optional    string    body    依赖类型
  --jobRelation.[N].scriptId
    optional    string    body    脚本ID
  --jobRelation.[N].scriptName
    optional    string    body    脚本名称
  --jobRelation.[N].taskId
    optional    integer    body    作业ID
  --jobRelation.[N].taskName
    optional    string    body    作业名称
  --jobRelation.[N].userName
    optional    string    body    用户名
  --jobRelation.[N].version
    optional    integer    body    版本号
  --location
    optional    string    body    资源文件所在OBS路径
  --name
    optional    string    body    资源名称，只能包含英文字母、数字、中文字符、下划线或中划线。
  --type
    optional    string    body    资源类型:
      - archive: 压缩包
      - file: 文件
      - jar: jar文件
      - pyFile：python文件
```

## 请求示例

1. 执行 `hcloud DGC UpdateResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DGC UpdateResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dependFiles": [
      {}
    ],
    "dependPackages": [
      {
        "location": "value",
        "type": "value"
      }
    ],
    "desc": "value",
    "directory": "value",
    "id": "value",
    "jobRelation": [
      {
        "deleted": true,
        "relationId": "value",
        "relationType": "value",
        "scriptId": "value",
        "scriptName": "value",
        "taskId": 1,
        "taskName": "value",
        "userName": "value",
        "version": 1
      }
    ],
    "location": "value",
    "name": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value",
    "resource_id": "value"
  }
}
```

```bash
hcloud DGC UpdateResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
