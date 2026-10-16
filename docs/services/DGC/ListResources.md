# ListResources

查询资源列表

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/resources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --limit
    optional    integer    query    分页参数:每页限定数量
  --offset
    optional    integer    query    分页参数：页数
  --resourceName
    optional    string    query    资源名称
```

## 请求示例

1. 执行 `hcloud DGC ListResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DGC ListResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "resourceName": "value"
  }
}
```

```bash
hcloud DGC ListResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总的资源个数
  resources.[N].id
    string    资源id
  resources.[N].name
    string    资源名称，只能包含英文字母、数字、中文字符、下划线或中划线。
  resources.[N].type
    string    资源类型:
      - archive: 压缩包
      - file: 文件
      - jar: jar文件
      - pyFile：python文件
  resources.[N].location
    string    资源文件所在OBS路径
  resources.[N].dependFiles.[N]
    array<string>    主Jar包所依赖的JAR包、properties文件
  resources.[N].desc
    string    资源描述
  resources.[N].directory
    string    资源所在目录
  resources.[N].dependPackages.[N].type
    string    文件类型
  resources.[N].dependPackages.[N].location
    string    文件路径
  resources.[N].jobRelation.[N].relationType
    string    依赖类型
  resources.[N].jobRelation.[N].taskName
    string    作业名称
  resources.[N].jobRelation.[N].taskId
    integer    作业ID
  resources.[N].jobRelation.[N].scriptName
    string    脚本名称
  resources.[N].jobRelation.[N].scriptId
    string    脚本ID
  resources.[N].jobRelation.[N].userName
    string    用户名
  resources.[N].jobRelation.[N].version
    integer    版本号
  resources.[N].jobRelation.[N].relationId
    string    依赖类型ID
  resources.[N].jobRelation.[N].deleted
    boolean    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "depend_files": [
        "obs://myBucket/depend1.jar",
        "obs://myBucket/depend2.jar"
      ],
      "desc": "mpreduce jar",
      "directory": "/resource",
      "id": "c96a71b4-f452-4733-ba03-652b5fdaa9c9",
      "location": "obs://myBucket/hadoop-mapreduce-examples-2.4.1.jar",
      "name": "mpreduce",
      "type": "jar"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.3051",
  "error_msg": "The request parameter is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
