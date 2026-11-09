# ImportGraph

增量导入图数据。

- 云服务：GES（GES）
- 接口版本：v1
- 请求方式：`POST 03 /v1.0/{{project_id}}/graphs/{{graph_id}}/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --action_id
    required    string    query    图actionId
  --action
    optional    string    body    处理方式，取值为allow，ignore和override，默认为allow。
    - allow表示允许重复边。
    - ignore表示忽略之后的重复边。
    - override表示覆盖之前的重复边。
  --delimiter
    optional    string    body    csv格式文件字段分隔符，默认值为逗号（,）。list/set类型的字段内元素分隔符默认为分号（;）。
  --edgesetFormat
    optional    string    body    边数据集格式。当前仅支持csv。
    
    默认为csv。
  --edgesetPath
    optional    string    body    边文件目录或边文件名。
  --ignoreLabel
    optional    boolean    body    重复边的定义，是否忽略Label。取值为true或者false，默认取true。
    - true 表示重复边定义不包含Label，即用<源点，终点>标记一条边，不包含Label。
    - false 表示重复边定义包含Label，即用<源点，终点，Label>标记一条边。
  --logDir
    optional    string    body    导入图日志存放目录，用于存储导入失败的数据和详细错入原因。
  --offline
    optional    boolean    body    是否离线导入，取值为true或者false，默认取false。
    - true 表示离线导入，导入速度较快，但导入过程中图处于锁定状态，不可读不可写。
    - false 表示在线导入，相对离线导入，在线导入速度略慢，但导入过程中图并未锁定，可读不可写。
  --parallelEdge
    optional    object    body    重复边处理
  --schemaPath
    optional    string    body    新增数据的元数据文件路径。
  --trimQuote
    optional    string    body    csv格式文件字段包围符，默认值为双引号（"）。用来包围一个字段，如字段中含有分隔符或者换行等。
  --vertexsetFormat
    optional    string    body    点数据集格式。当前仅支持csv。
    
    默认为csv。
  --vertexsetPath
    optional    string    body    点文件目录或点文件名。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GES ImportGraph/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GES ImportGraph/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "string",
    "delimiter": "string",
    "edgesetFormat": "csv",
    "edgesetPath": "testbucket/demo_movie/edges/",
    "ignoreLabel": true,
    "logDir": "testbucket/importlogdir",
    "offline": false,
    "parallelEdge": {},
    "schemaPath": "testbucket/demo_movie/incremental_data_schema.xml",
    "trimQuote": "string",
    "vertexsetFormat": "csv",
    "vertexsetPath": "testbucket/demo_movie/vertices/"
  },
  "path": {
    "graph_id": "value",
    "project_id": "value"
  },
  "query": {
    "action_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GES ImportGraph/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errorMessage
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误信息。
  errorCode
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误码。
  jobId
    string    执行该异步任务的jobId。
    >可以查询jobId查看任务执行状态、获取返回结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobId": "b4f2e9a0-0439-4edd-a3ad-199bb523b613"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errorCode": "GES.8013",
  "errorMessage": "parameter format error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
