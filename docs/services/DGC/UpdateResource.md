# UpdateResource

修改资源

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/resources/{{resource_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DGC UpdateResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DGC UpdateResource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dependFiles": [
      {}
    ],
    "dependPackages": [
      {
        "location": "string",
        "type": "string"
      }
    ],
    "desc": "string",
    "directory": "string",
    "id": "string",
    "jobRelation": [
      {
        "deleted": true,
        "relationId": "string",
        "relationType": "string",
        "scriptId": "string",
        "scriptName": "string",
        "taskId": 0,
        "taskName": "string",
        "userName": "string",
        "version": 0
      }
    ],
    "location": "obs://myBucket/test.jar",
    "name": "string",
    "type": "archive"
  },
  "path": {
    "project_id": "value",
    "resource_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DGC UpdateResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
