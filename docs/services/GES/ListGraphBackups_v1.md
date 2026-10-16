# ListGraphBackups

查询某个图下的备份列表。

- 云服务：GES（GES）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/graphs/{{graph_id}}/backups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --limit
    optional    integer    query    每页资源数量的最大值，默认为10。
  --offset
    optional    integer    query    本次请求的起始位置，默认为0。
```

## 请求示例

```bash
hcloud GES ListGraphBackups/v1 --cli-profile=profileName --project_id=value --graph_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errorMessage
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误信息。
  errorCode
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误码。
  backupCount
    integer    备份总个数。请求失败时。字段为空。
  backupList.[N].id
    string    备份ID。
  backupList.[N].name
    string    备份名称。
  backupList.[N].backupMethod
    string    备份方法，取值为auto或manual。
  backupList.[N].graphId
    string    备份关联的图ID。
  backupList.[N].graphName
    string    备份关联的图Name。
  backupList.[N].graphStatus
    string    备份关联的图状态。
  backupList.[N].graphSizeTypeIndex
    string    备份关联的图规格。
  backupList.[N].dataStoreVersion
    string    备份关联的图版本。
  backupList.[N].arch
    string    备份关联的图CPU架构。
  backupList.[N].status
    string    备份状态。
    
    - backing_up：备份中
    - success：备份成功
    - failed：备份失败
  backupList.[N].startTimestamp
    integer    备份开始时间戳。
  backupList.[N].startTime
    string    备份时间。
  backupList.[N].endTimestamp
    integer    备份结束时间戳。
  backupList.[N].endTime
    string    备份时间。
  backupList.[N].size
    integer    备份文件大小，单位为MB。
  backupList.[N].duration
    integer    备份时间，单位为秒。
  backupList.[N].encrypted
    boolean    是否加密。true表示加密，默认值为"false"，不加密。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backupCount": 2,
  "backupList": [
    {
      "endTime": "2018-07-23T07:13:21",
      "endTimestamp": 1532301201000,
      "graphId": "f1529b88-c958-493e-8452-fccfe932cde1",
      "graphName": "demo",
      "id": "c3d74610-d523-424d-a2fc-b115bf32dcf2",
      "name": "demo-20180723151214",
      "startTime": "2018-07-23T07:12:14",
      "startTimestamp": 1532301134000,
      "status": "success"
    },
    {
      "endTime": "2018-07-23T07:23:56",
      "endTimestamp": 1532301836000,
      "graphId": "f1529b88-c958-493e-8452-fccfe932cde1",
      "graphName": "demo",
      "id": "b6d3258c-b17f-48b2-9f0a-40733f82402f",
      "name": "demo-20180723152251",
      "startTime": "2018-07-23T07:22:51",
      "startTimestamp": 1532301771000,
      "status": "success"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errorCode": "GES.7000",
  "errorMessage": "The graph does not exist or has been deleted."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
